package staffinvitations

import (
	"errors"
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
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
	prop := appmiddleware.CurrentProperty(r)
	form, err := r.Validate[StoreInvitation]()
	if err != nil {
		return web.Fail(err)
	}

	role := appmiddleware.CurrentRole(r)
	isOwner := role != nil && role.IsOwner()

	res, err := actions.InviteStaff(r, prop, models.CurrentUser(r), isOwner, form.Email, form.RoleID)
	if err != nil {
		switch {
		case errors.Is(err, actions.ErrEmailAlreadyRegistered), errors.Is(err, actions.ErrInvitationAlreadyOpen):
			return web.Invalid("email", err.Error())
		case errors.Is(err, actions.ErrRoleNotFound), errors.Is(err, actions.ErrOnlyOwnerAssignsOwner), errors.Is(err, actions.ErrRoleExceedsActor):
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
	prop := appmiddleware.CurrentProperty(r)
	invID, err := r.PathInt("invitation")
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.RevokeStaffInvitation(r, prop, models.CurrentUser(r), invID); err != nil {
		if errors.Is(err, actions.ErrInvitationInvalid) {
			return web.Invalid("invitation", err.Error())
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Invitation revoked.")
	return web.Redirect(fmt.Sprintf("/p/%s/settings/staff", prop.Code))
}
