package onboarding

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/urls"

	"app/actions/access"
	"app/mails"
	"app/models"
)

var (
	ErrPropertyHasOwner        = errors.New("This property already has an owner. Ask them to invite staff from Settings.")
	ErrOwnerInvitePending      = errors.New("This property already has a pending owner invitation. Ask the recipient to check their email or wait for the invitation to expire.")
	ErrPropertyInviteSuspended = errors.New("Reactivate this property before inviting an owner.")
)

func InviteFirstOwner(ctx context.Context, code string, actor *models.User, email, name string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		prop, err := db.SelectOne[models.Property](ctx, "select * from properties where code = ? for update", code)
		if err != nil {
			return err
		}
		if prop.Status == models.PropertySuspended {
			return ErrPropertyInviteSuspended
		}
		role, err := model.Query[models.Role]().WhereEq("property_id", prop.ID).WhereEq("default_role", models.RoleOwner).First(ctx)
		if err != nil {
			return err
		}
		if err := checkFirstOwnerInvitation(ctx, prop.ID, role.ID); err != nil {
			return err
		}

		invite, err := access.InviteStaff(ctx, &prop, actor, true, email, role.ID)
		if err != nil {
			return err
		}
		if name != "" {
			if _, err := db.Exec(ctx, "update staff_invitations set name = ? where id = ?", name, invite.Invitation.ID); err != nil {
				return err
			}
		}
		link, err := urls.Route(ctx, "invitations.show", "token", invite.PlainToken)
		if err != nil {
			return err
		}
		return mail.To(mail.Addr(invite.Invitation.Email)).Queue(ctx, mails.FirstOwnerInvitation{
			PropertyName: prop.Name,
			OwnerName:    name,
			AcceptURL:    link,
		})
	})
}

func checkFirstOwnerInvitation(ctx context.Context, propertyID, roleID int64) error {
	hasOwner, err := db.SelectOne[bool](ctx, `
		select exists(select 1 from property_memberships
			where property_id = ? and role_id = ? and deactivated_at is null)
	`, propertyID, roleID)
	if err != nil {
		return err
	}
	if hasOwner {
		return ErrPropertyHasOwner
	}

	now := date.Now(ctx)
	hasInvite, err := db.SelectOne[bool](ctx, `
		select exists(select 1 from staff_invitations where property_id = ? and role_id = ?
			and accepted_at is null and revoked_at is null and expires_at > ?)
	`, propertyID, roleID, now)
	if err != nil {
		return err
	}
	if hasInvite {
		return ErrOwnerInvitePending
	}

	_, err = db.Exec(ctx, `
		update staff_invitations set revoked_at = ?, updated_at = ? where property_id = ? and role_id = ?
			and accepted_at is null and revoked_at is null and expires_at <= ?
	`, now, now, propertyID, roleID, now)
	return err
}

// CreateFirstOwner makes the first owner's account straight away with a password the admin chose, instead of
// emailing a setup link. The owner must change the password at first sign-in. Unless the admin confirmed the
// address, the owner is sent the normal verification link afterwards.
func CreateFirstOwner(ctx context.Context, code string, actor *models.User, name, email, password string, verified bool) (models.User, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.User, error) {
		prop, err := db.SelectOne[models.Property](ctx, "select * from properties where code = ? for update", code)
		if err != nil {
			return models.User{}, err
		}
		if prop.Status == models.PropertySuspended {
			return models.User{}, ErrPropertyInviteSuspended
		}
		role, err := model.Query[models.Role]().WhereEq("property_id", prop.ID).WhereEq("default_role", models.RoleOwner).First(ctx)
		if err != nil {
			return models.User{}, err
		}
		if err := checkFirstOwnerInvitation(ctx, prop.ID, role.ID); err != nil {
			return models.User{}, err
		}
		return access.CreateOwnerAccount(ctx, &prop, actor, role.ID, name, email, password, verified)
	})
}
