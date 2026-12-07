package access

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

const InvitationValidDays = 7

var (
	ErrEmailAlreadyRegistered = errors.New("an account with this email already exists")
	ErrInvitationAlreadyOpen  = errors.New("an open invitation already exists for this email")
	ErrOnlyOwnerAssignsOwner  = errors.New("only an owner can assign the owner role")
	ErrInvitationInvalid      = errors.New("this invitation link is invalid or has expired")
)

type InviteResult struct {
	Invitation models.StaffInvitation
	PlainToken string
}

func InviteStaff(ctx context.Context, prop *models.Property, actor *models.User, actorIsOwner bool, email string, roleID int64) (InviteResult, error) {
	normalized := strings.ToLower(strings.TrimSpace(email))
	return db.TransactionValue(ctx, func(ctx context.Context) (InviteResult, error) {
		role, err := findAssignableRole(ctx, prop.ID, roleID, actorIsOwner)
		if err != nil {
			return InviteResult{}, err
		}
		if err := lockStaffEmail(ctx, normalized); err != nil {
			return InviteResult{}, err
		}

		exists, err := db.SelectOne[bool](ctx, "select exists(select 1 from users where lower(email) = ?)", normalized)
		if err != nil {
			return InviteResult{}, err
		}
		if exists {
			return InviteResult{}, ErrEmailAlreadyRegistered
		}

		plain, tokenHash, err := generateInviteToken()
		if err != nil {
			return InviteResult{}, err
		}

		inv, err := insertInvitation(ctx, prop.ID, actor, normalized, role.ID, tokenHash)
		if err != nil {
			return InviteResult{}, err
		}

		err = core.LogActivity(ctx, new(prop.ID), actor, "staff.invited", "staff_invitation", inv.ID, map[string]any{"email": normalized, "role": role.Name})
		return InviteResult{Invitation: inv, PlainToken: plain}, err
	})
}

func AcceptStaffInvitation(ctx context.Context, plainToken, name, password string) (models.User, error) {
	tokenHash := hashInviteToken(plainToken)
	return db.TransactionValue(ctx, func(ctx context.Context) (models.User, error) {
		inv, err := db.SelectOne[models.StaffInvitation](ctx, "select * from staff_invitations where token_hash = ? for update", tokenHash)
		if db.IsNotFound(err) {
			return models.User{}, ErrInvitationInvalid
		}
		if err != nil {
			return models.User{}, err
		}

		now := date.Now(ctx)
		if !inv.IsOpen() || now.After(inv.ExpiresAt) {
			return models.User{}, ErrInvitationInvalid
		}

		user, err := createInvitedUser(ctx, inv, name, password, now)
		if err != nil {
			return models.User{}, err
		}

		inv.AcceptedAt = &now
		if err := model.Save(ctx, &inv); err != nil {
			return models.User{}, err
		}

		err = core.LogActivity(ctx, new(inv.PropertyID), &user, "staff.invitation-accepted", "user", user.ID, map[string]any{"email": user.Email})
		return user, err
	})
}

func RevokeStaffInvitation(ctx context.Context, prop *models.Property, actor *models.User, invitationID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		inv, err := db.SelectOne[models.StaffInvitation](
			ctx,
			"select * from staff_invitations where id = ? and property_id = ? for update",
			invitationID, prop.ID,
		)
		if err != nil {
			return err
		}
		if !inv.IsOpen() {
			return ErrInvitationInvalid
		}

		now := date.Now(ctx)
		inv.RevokedAt = &now
		if err := model.Save(ctx, &inv); err != nil {
			return err
		}

		return core.LogActivity(ctx, new(prop.ID), actor, "staff.invitation-revoked", "staff_invitation", inv.ID, map[string]any{"email": inv.Email})
	})
}

func LookupOpenInvitation(ctx context.Context, plainToken string) (models.StaffInvitation, bool, error) {
	inv, err := model.Query[models.StaffInvitation]().
		WhereEq("token_hash", hashInviteToken(plainToken)).
		With("role").
		First(ctx)
	if db.IsNotFound(err) {
		return models.StaffInvitation{}, false, nil
	}
	if err != nil {
		return models.StaffInvitation{}, false, err
	}
	if !inv.IsOpen() || date.Now(ctx).After(inv.ExpiresAt) {
		return models.StaffInvitation{}, false, nil
	}

	return inv, true, nil
}

func findAssignableRole(ctx context.Context, propertyID, roleID int64, actorIsOwner bool) (models.Role, error) {
	role, err := model.Query[models.Role]().WhereEq("id", roleID).WhereEq("property_id", propertyID).First(ctx)
	if db.IsNotFound(err) {
		return models.Role{}, ErrRoleNotFound
	}
	if err != nil {
		return models.Role{}, err
	}
	if role.IsOwner() && !actorIsOwner {
		return models.Role{}, ErrOnlyOwnerAssignsOwner
	}
	if err := ensureActorHoldsRole(ctx, actorIsOwner, role); err != nil {
		return models.Role{}, err
	}

	return role, nil
}

func insertInvitation(ctx context.Context, propertyID int64, actor *models.User, email string, roleID int64, tokenHash string) (models.StaffInvitation, error) {
	now := date.Now(ctx)
	var invitedBy *int64
	if actor != nil {
		invitedBy = new(actor.ID)
	}

	inv := models.StaffInvitation{
		PropertyID: propertyID,
		Email:      email,
		RoleID:     roleID,
		TokenHash:  tokenHash,
		ExpiresAt:  now.AddDate(0, 0, InvitationValidDays),
		LastSentAt: now,
		InvitedBy:  invitedBy,
	}
	if err := model.Create(ctx, &inv); err != nil {
		if db.IsUniqueViolation(err) {
			return models.StaffInvitation{}, ErrInvitationAlreadyOpen
		}
		return models.StaffInvitation{}, err
	}

	return inv, nil
}

func createInvitedUser(ctx context.Context, inv models.StaffInvitation, name, password string, now interface{}) (models.User, error) {
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return models.User{}, err
	}

	ts := date.Now(ctx)
	user := models.User{
		PropertyID:      new(inv.PropertyID),
		Name:            strings.TrimSpace(name),
		Email:           inv.Email,
		EmailVerifiedAt: &ts,
		Password:        hashed,
	}
	if err := model.Create(ctx, &user); err != nil {
		if db.IsUniqueViolation(err) {
			return models.User{}, ErrInvitationInvalid
		}
		return models.User{}, err
	}

	membership := models.PropertyMembership{PropertyID: inv.PropertyID, UserID: user.ID, RoleID: inv.RoleID}
	return user, model.Create(ctx, &membership)
}

func generateInviteToken() (string, string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", "", err
	}
	plain := hex.EncodeToString(buf)
	return plain, hashInviteToken(plain), nil
}

func hashInviteToken(plain string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(plain)))
	return hex.EncodeToString(sum[:])
}
