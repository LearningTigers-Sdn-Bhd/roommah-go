package platform

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

const PartnerSignupSessionKey = "partner.signup-code"

var ErrPartnerEmailInUse = errors.New("this email already belongs to an account or has a pending invitation")

func InvitePartner(ctx context.Context, actor *models.User, name, prefix, email string) (models.Partner, string, error) {
	token := rand.Text()
	code, err := generateSignupCode()
	if err != nil {
		return models.Partner{}, "", err
	}
	partner, err := db.TransactionValue(ctx, func(ctx context.Context) (models.Partner, error) {
		exists, err := db.SelectOne[bool](ctx, `
			select exists(select 1 from users where lower(email)=?) or exists(
				select 1 from partner_invitations where email=? and accepted_at is null and expires_at>?)
		`, email, email, date.Now(ctx))
		if err != nil {
			return models.Partner{}, err
		}
		if exists {
			return models.Partner{}, ErrPartnerEmailInUse
		}
		p := models.Partner{Name: name, CodePrefix: prefix, SignupCode: code, Status: models.PartnerInvited}
		if err := model.Create(ctx, &p); err != nil {
			return models.Partner{}, err
		}
		now := date.Now(ctx)
		inv := models.PartnerInvitation{PartnerID: p.ID, Email: email, TokenHash: partnerTokenHash(token), CreatedAt: now, ExpiresAt: now.Add(7 * 24 * time.Hour)}
		if err := model.Create(ctx, &inv); err != nil {
			return models.Partner{}, err
		}
		return p, core.LogActivity(ctx, nil, actor, "partner.invited", "partner", p.ID, map[string]any{"prefix": prefix})
	})
	return partner, token, err
}

func OpenPartnerInvitation(ctx context.Context, token string) (models.PartnerInvitation, error) {
	return model.Query[models.PartnerInvitation]().WhereEq("token_hash", partnerTokenHash(token)).
		WhereNull("accepted_at").WhereGt("expires_at", date.Now(ctx)).First(ctx)
}

func AcceptPartnerInvitation(ctx context.Context, token, name, password string) (models.User, error) {
	passwordHash, err := hash.Make(ctx, password)
	if err != nil {
		return models.User{}, err
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (models.User, error) {
		now := date.Now(ctx)
		inv, err := db.SelectOne[models.PartnerInvitation](ctx, `
			select * from partner_invitations where token_hash=? and accepted_at is null and expires_at>? for update
		`, partnerTokenHash(token), now)
		if err != nil {
			return models.User{}, err
		}
		partner, err := db.SelectOne[models.Partner](ctx, "select * from partners where id=? and status='invited' for update", inv.PartnerID)
		if err != nil {
			return models.User{}, err
		}
		user := models.User{PartnerID: &partner.ID, Name: name, Email: inv.Email, Password: passwordHash, EmailVerifiedAt: &now}
		if err := model.Create(ctx, &user); err != nil {
			return models.User{}, err
		}
		partner.Status = models.PartnerActive
		inv.AcceptedAt = &now
		if err := model.Save(ctx, &partner); err != nil {
			return models.User{}, err
		}
		if err := model.Save(ctx, &inv); err != nil {
			return models.User{}, err
		}
		return user, core.LogActivity(ctx, nil, &user, "partner.accepted", "partner", partner.ID, nil)
	})
}

func partnerTokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func generateSignupCode() (string, error) {
	const letters = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	var b [6]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	for i := range b {
		b[i] = letters[b[i]%byte(len(letters))]
	}
	return string(b[:]), nil
}
