package actions

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/actions/core"
	"app/mails"
	"app/models"
)

type UnitOwnerLoginOutcome string

const (
	OwnerLoginUnchanged UnitOwnerLoginOutcome = "unchanged"
	OwnerLoginRemoved   UnitOwnerLoginOutcome = "removed"
	OwnerLoginCreated   UnitOwnerLoginOutcome = "created"
	OwnerLoginInvited   UnitOwnerLoginOutcome = "invited"
)

var (
	ErrOwnerLoginOtherKindAccount  = errors.New("this email belongs to another kind of Roommah account")
	ErrOwnerLoginNotAvailable      = errors.New("this login is not available")
	ErrOwnerLoginTakenByOtherOwner = errors.New("this email is already the portal login of another unit owner here")
	ErrOwnerLinkNotPending         = errors.New("this owner portal invitation is not pending")
	ErrOwnerInviteCooldown         = errors.New("please wait 5 minutes before resending this invitation")
	ErrOwnerPasswordResetShared    = errors.New("this login is linked to other properties, so the owner must reset their own password")
	ErrOwnerHasNoLogin             = errors.New("this unit owner has no open portal login")
)

type UnitOwnerLoginResult struct {
	Outcome      UnitOwnerLoginOutcome
	Link         *models.UnitOwnerUser
	TempPassword string
}

func setUnitOwnerLoginTx(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	owner *models.UnitOwner,
	rawEmail *string,
	portalURL, loginURL string,
) (UnitOwnerLoginResult, error) {
	email := ""
	if rawEmail != nil {
		email = strings.ToLower(strings.TrimSpace(*rawEmail))
	}

	existingLink, hasLink, err := findOpenOwnerLink(ctx, owner.ID)
	if err != nil {
		return UnitOwnerLoginResult{}, err
	}

	if email == "" {
		if !hasLink {
			return UnitOwnerLoginResult{Outcome: OwnerLoginUnchanged}, nil
		}
		if err := revokeOwnerLinkTx(ctx, prop.ID, actor, owner.ID, existingLink.ID); err != nil {
			return UnitOwnerLoginResult{}, err
		}
		return UnitOwnerLoginResult{Outcome: OwnerLoginRemoved}, nil
	}

	if hasLink && existingLink.User != nil && strings.EqualFold(existingLink.User.Email, email) {
		return UnitOwnerLoginResult{Outcome: OwnerLoginUnchanged, Link: &existingLink}, nil
	}

	existingUser, found, err := findUserByLowerEmail(ctx, email)
	if err != nil {
		return UnitOwnerLoginResult{}, err
	}

	if found {
		return attachExistingOwnerUserTx(ctx, prop, actor, owner, existingUser, hasLink, existingLink, portalURL)
	}

	return createNewOwnerUserTx(ctx, prop, actor, owner, email, hasLink, existingLink, loginURL)
}

func attachExistingOwnerUserTx(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	owner *models.UnitOwner,
	existingUser models.User,
	hasLink bool,
	existingLink models.UnitOwnerUser,
	portalURL string,
) (UnitOwnerLoginResult, error) {
	if !existingUser.IsUnitOwner {
		return UnitOwnerLoginResult{}, ErrOwnerLoginOtherKindAccount
	}
	if !existingUser.IsActive() {
		return UnitOwnerLoginResult{}, ErrOwnerLoginNotAvailable
	}

	takenElsewhere, err := db.SelectOne[bool](ctx, `
		select exists(
			select 1 from unit_owner_users
			where property_id = ? and user_id = ? and unit_owner_id <> ? and status in ('pending', 'active')
		)
	`, prop.ID, existingUser.ID, owner.ID)
	if err != nil {
		return UnitOwnerLoginResult{}, err
	}
	if takenElsewhere {
		return UnitOwnerLoginResult{}, ErrOwnerLoginTakenByOtherOwner
	}

	if hasLink {
		if err := revokeOwnerLinkTx(ctx, prop.ID, actor, owner.ID, existingLink.ID); err != nil {
			return UnitOwnerLoginResult{}, err
		}
	}

	now := date.Now(ctx)
	var invitedBy *int64
	if actor != nil {
		invitedBy = new(actor.ID)
	}
	link := models.UnitOwnerUser{
		PropertyID:  prop.ID,
		UnitOwnerID: owner.ID,
		UserID:      existingUser.ID,
		Status:      models.OwnerLinkPending,
		InvitedBy:   invitedBy,
		LastSentAt:  &now,
	}
	if err := model.Create(ctx, &link); err != nil {
		return UnitOwnerLoginResult{}, err
	}
	_ = mail.To(existingUser.MailAddress()).Send(ctx, mails.OwnerPortalLinkInvitation{
		PropertyName:  prop.Name,
		UnitOwnerName: owner.Name,
		PortalURL:     portalURL,
	})
	err = core.LogActivity(ctx, new(prop.ID), actor, "unit_owner.login_set", "unit_owner", owner.ID, map[string]any{
		"outcome": OwnerLoginInvited, "user_id": existingUser.ID,
	})
	return UnitOwnerLoginResult{Outcome: OwnerLoginInvited, Link: &link}, err
}

func createNewOwnerUserTx(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	owner *models.UnitOwner,
	email string,
	hasLink bool,
	existingLink models.UnitOwnerUser,
	loginURL string,
) (UnitOwnerLoginResult, error) {
	openStaffInvite, err := db.SelectOne[bool](ctx, `
		select exists(select 1 from staff_invitations where lower(email) = ? and accepted_at is null and revoked_at is null)
	`, email)
	if err != nil {
		return UnitOwnerLoginResult{}, err
	}
	if openStaffInvite {
		return UnitOwnerLoginResult{}, ErrOwnerLoginOtherKindAccount
	}

	if hasLink {
		if err := revokeOwnerLinkTx(ctx, prop.ID, actor, owner.ID, existingLink.ID); err != nil {
			return UnitOwnerLoginResult{}, err
		}
	}

	tempPass, hashed, err := generateOwnerTempPassword(ctx)
	if err != nil {
		return UnitOwnerLoginResult{}, err
	}
	now := date.Now(ctx)
	user := models.User{
		IsUnitOwner: true, Name: owner.Name, Email: email, EmailVerifiedAt: &now,
		Password: hashed, EmailDeviceCheck: true, MustChangePassword: true,
	}
	if err := model.Create(ctx, &user); err != nil {
		return UnitOwnerLoginResult{}, err
	}
	var invitedBy *int64
	if actor != nil {
		invitedBy = new(actor.ID)
	}
	link := models.UnitOwnerUser{
		PropertyID: prop.ID, UnitOwnerID: owner.ID, UserID: user.ID,
		Status: models.OwnerLinkActive, InvitedBy: invitedBy, LastSentAt: &now, AcceptedAt: &now,
	}
	if err := model.Create(ctx, &link); err != nil {
		return UnitOwnerLoginResult{}, err
	}
	_ = mail.To(user.MailAddress()).Send(ctx, mails.OwnerPortalWelcome{
		PropertyName: prop.Name, UnitOwnerName: owner.Name, LoginURL: loginURL,
	})
	// Never log tempPass.
	err = core.LogActivity(ctx, new(prop.ID), actor, "unit_owner.login_set", "unit_owner", owner.ID, map[string]any{
		"outcome": OwnerLoginCreated, "user_id": user.ID,
	})
	return UnitOwnerLoginResult{Outcome: OwnerLoginCreated, Link: &link, TempPassword: tempPass}, err
}

func ResendUnitOwnerInvitation(ctx context.Context, prop *models.Property, actor *models.User, ownerID int64, portalURL string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		owner, err := lockUnitOwner(ctx, prop.ID, ownerID)
		if err != nil {
			return err
		}
		link, ok, err := findOpenOwnerLink(ctx, owner.ID)
		if err != nil {
			return err
		}
		if !ok || link.Status != models.OwnerLinkPending || link.User == nil {
			return ErrOwnerLinkNotPending
		}

		now := date.Now(ctx)
		if link.LastSentAt != nil && now.Sub(*link.LastSentAt) < 5*time.Minute {
			return ErrOwnerInviteCooldown
		}
		link.LastSentAt = &now
		if err := model.Save(ctx, &link); err != nil {
			return err
		}
		_ = mail.To(link.User.MailAddress()).Send(ctx, mails.OwnerPortalLinkInvitation{
			PropertyName:  prop.Name,
			UnitOwnerName: owner.Name,
			PortalURL:     portalURL,
		})
		return core.LogActivity(ctx, new(prop.ID), actor, "unit_owner.login_resent", "unit_owner", owner.ID, map[string]any{"user_id": link.UserID})
	})
}

func ResetUnitOwnerPassword(ctx context.Context, prop *models.Property, actor *models.User, ownerID int64) (string, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (string, error) {
		owner, err := lockUnitOwner(ctx, prop.ID, ownerID)
		if err != nil {
			return "", err
		}
		link, ok, err := findOpenOwnerLink(ctx, owner.ID)
		if err != nil {
			return "", err
		}
		if !ok || link.User == nil {
			return "", ErrOwnerHasNoLogin
		}

		otherLinks, err := db.SelectOne[int64](ctx, `
			select count(*) from unit_owner_users
			where user_id = ? and id <> ? and status in ('pending', 'active')
		`, link.UserID, link.ID)
		if err != nil {
			return "", err
		}
		if otherLinks > 0 {
			return "", ErrOwnerPasswordResetShared
		}

		tempPass, hashed, err := generateOwnerTempPassword(ctx)
		if err != nil {
			return "", err
		}
		if _, err := db.Exec(ctx, "update users set password = ?, must_change_password = true, updated_at = ? where id = ?", hashed, date.Now(ctx), link.UserID); err != nil {
			return "", err
		}
		// Never log tempPass.
		err = core.LogActivity(ctx, new(prop.ID), actor, "unit_owner.password_reset", "unit_owner", owner.ID, map[string]any{"user_id": link.UserID})
		return tempPass, err
	})
}

func AcceptUnitOwnerLink(ctx context.Context, user *models.User, linkID int64) (models.UnitOwnerUser, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.UnitOwnerUser, error) {
		link, err := db.SelectOne[models.UnitOwnerUser](ctx, `
			select * from unit_owner_users where id = ? and user_id = ? and status = 'pending' for update
		`, linkID, user.ID)
		if err != nil {
			return models.UnitOwnerUser{}, err
		}
		now := date.Now(ctx)
		link.Status = models.OwnerLinkActive
		link.AcceptedAt = &now
		if err := model.Save(ctx, &link); err != nil {
			return models.UnitOwnerUser{}, err
		}
		err = core.LogActivity(ctx, new(link.PropertyID), user, "unit_owner.link_accepted", "unit_owner", link.UnitOwnerID, map[string]any{"link_id": link.ID})
		return link, err
	})
}

func DeclineUnitOwnerLink(ctx context.Context, user *models.User, linkID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		link, err := db.SelectOne[models.UnitOwnerUser](ctx, `
			select * from unit_owner_users where id = ? and user_id = ? and status = 'pending' for update
		`, linkID, user.ID)
		if err != nil {
			return err
		}
		now := date.Now(ctx)
		link.Status = models.OwnerLinkRevoked
		link.RevokedAt = &now
		if err := model.Save(ctx, &link); err != nil {
			return err
		}
		return core.LogActivity(ctx, new(link.PropertyID), user, "unit_owner.link_declined", "unit_owner", link.UnitOwnerID, map[string]any{"link_id": link.ID})
	})
}

func findOpenOwnerLink(ctx context.Context, ownerID int64) (models.UnitOwnerUser, bool, error) {
	link, err := model.Query[models.UnitOwnerUser]().
		WhereEq("unit_owner_id", ownerID).
		WhereIn("status", []any{models.OwnerLinkPending, models.OwnerLinkActive}).
		With("user").
		First(ctx)
	if db.IsNotFound(err) {
		return models.UnitOwnerUser{}, false, nil
	}
	if err != nil {
		return models.UnitOwnerUser{}, false, err
	}
	return link, true, nil
}

func findUserByLowerEmail(ctx context.Context, email string) (models.User, bool, error) {
	u, err := db.SelectOne[models.User](ctx, "select * from users where lower(email) = ?", email)
	if db.IsNotFound(err) {
		return models.User{}, false, nil
	}
	if err != nil {
		return models.User{}, false, err
	}
	return u, true, nil
}

func revokeOwnerLinkTx(ctx context.Context, propertyID int64, actor *models.User, ownerID, linkID int64) error {
	now := date.Now(ctx)
	if _, err := db.Exec(ctx, "update unit_owner_users set status = 'revoked', revoked_at = ?, updated_at = ? where id = ?", now, now, linkID); err != nil {
		return err
	}
	return core.LogActivity(ctx, new(propertyID), actor, "unit_owner.login_removed", "unit_owner", ownerID, map[string]any{"link_id": linkID})
}

func generateOwnerTempPassword(ctx context.Context) (string, string, error) {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return "", "", err
	}
	plain := base64.RawURLEncoding.EncodeToString(buf)
	hashed, err := hash.Make(ctx, plain)
	return plain, hashed, err
}
