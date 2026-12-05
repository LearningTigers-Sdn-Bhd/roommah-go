package staffinvitations

import (
	"errors"
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/access"
	"app/guards"
	"app/models"
)

type StoreInvitation struct {
	Email  string `json:"email" transform:"lowercase"`
	RoleID int64  `json:"role_id"`
}

func (f *StoreInvitation) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.RoleID, rule.Required, rule.Min(1)),
	)
}

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	form, err := r.Validate[StoreInvitation]()
	if err != nil {
		return web.Fail(err)
	}

	role := guards.CurrentRole(r)
	isOwner := role != nil && role.IsOwner()

	res, err := access.InviteStaff(r, prop, models.CurrentUser(r), isOwner, form.Email, form.RoleID)
	if err != nil {
		switch {
		case errors.Is(err, access.ErrEmailAlreadyRegistered), errors.Is(err, access.ErrInvitationAlreadyOpen):
			return web.Invalid("email", err.Error())
		case errors.Is(err, access.ErrRoleNotFound), errors.Is(err, access.ErrOnlyOwnerAssignsOwner), errors.Is(err, access.ErrRoleExceedsActor):
			return web.Invalid("role_id", err.Error())
		default:
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Invitation created for %s.", res.Invitation.Email))
	inertia.Flash(r, "inviteToken", res.PlainToken)
	return web.Redirect(fmt.Sprintf("/p/%s/settings/staff", prop.Code))
}

func Destroy(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	invID, err := r.PathInt("invitation")
	if err != nil {
		return web.Fail(err)
	}

	if err := access.RevokeStaffInvitation(r, prop, models.CurrentUser(r), invID); err != nil {
		if errors.Is(err, access.ErrInvitationInvalid) {
			return web.Invalid("invitation", err.Error())
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Invitation revoked.")
	return web.Redirect(fmt.Sprintf("/p/%s/settings/staff", prop.Code))
}
