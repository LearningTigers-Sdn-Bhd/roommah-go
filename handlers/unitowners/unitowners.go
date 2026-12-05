package unitowners

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type SaveOwnerForm struct {
	Kind               string  `json:"kind"`
	Name               string  `json:"name"`
	IdentityNumber     *string `json:"identity_number"`
	Gender             *string `json:"gender"`
	Phone              *string `json:"phone"`
	Email              *string `json:"email"`
	Address            *string `json:"address"`
	RegistrationNumber *string `json:"registration_number"`
	PICName            *string `json:"pic_name"`
	PICIdentityNumber  *string `json:"pic_identity_number"`
	PICGender          *string `json:"pic_gender"`
	PICPhone           *string `json:"pic_phone"`
	PICEmail           *string `json:"pic_email"`
	Notes              *string `json:"notes"`
	LoginEmail         *string `json:"login_email"`
}

func (f *SaveOwnerForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In("individual", "company")),
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Email, rule.Email, rule.Max(255)),
		rule.Field(&f.PICEmail, rule.Email, rule.Max(255)),
		rule.Field(&f.LoginEmail, rule.Email, rule.Max(255)),
		rule.Field(&f.Notes, rule.Max(500)),
	)
}

func Index(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	dir, err := actions.LoadUnitOwnersDirectory(r, prop)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Settings/UnitOwners", inertia.Props{
		"directory":     dir,
		"kindOptions":   models.UnitOwnerKindOptions(),
		"canManage":     appmiddleware.HasPermission(r, models.PermUnitOwnersManage),
		"canRevealBank": appmiddleware.HasPermission(r, models.PermOwnerStatementsManage),
		"baseUrl":       "/p/" + prop.Code + "/settings/unit-owners",
	})
}

func Store(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	form, err := r.Validate[SaveOwnerForm]()
	if err != nil {
		return web.Fail(err)
	}

	portalURL, _ := urls.Route(r, "owner.index")
	loginURL, _ := urls.Route(r, "login")
	res, err := actions.CreateUnitOwner(r, prop, models.CurrentUser(r), form.toInput(), portalURL, loginURL)
	if err != nil {
		return mapOwnerSaveError(err)
	}

	msg := "Unit owner added."
	if res.TempPassword != "" {
		msg = fmt.Sprintf("Unit owner added. Temporary portal password: %s", res.TempPassword)
	} else if res.LoginOutcome == actions.OwnerLoginInvited {
		msg = "Unit owner added and portal link invitation sent."
	}
	inertia.Flash(r, "toast", msg)
	return web.Redirect("/p/" + prop.Code + "/settings/unit-owners")
}

func Update(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	ownerID, err := r.PathInt("owner")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[SaveOwnerForm]()
	if err != nil {
		return web.Fail(err)
	}

	portalURL, _ := urls.Route(r, "owner.index")
	loginURL, _ := urls.Route(r, "login")
	res, err := actions.UpdateUnitOwner(r, prop, models.CurrentUser(r), ownerID, form.toInput(), portalURL, loginURL)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return mapOwnerSaveError(err)
	}

	msg := "Unit owner saved."
	if res.TempPassword != "" {
		msg = fmt.Sprintf("Unit owner saved. Temporary portal password: %s", res.TempPassword)
	}
	inertia.Flash(r, "toast", msg)
	return web.Redirect("/p/" + prop.Code + "/settings/unit-owners")
}

func Destroy(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	ownerID, err := r.PathInt("owner")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if err := actions.ArchiveUnitOwner(r, prop, models.CurrentUser(r), ownerID); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, actions.ErrUnitOwnerHasActiveShare) || errors.Is(err, actions.ErrUnitOwnerArchived) {
			return web.Invalid("owner", err.Error())
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Unit owner archived.")
	return web.Redirect("/p/" + prop.Code + "/settings/unit-owners")
}

func (f SaveOwnerForm) toInput() actions.UnitOwnerInput {
	return actions.UnitOwnerInput{
		Kind:               models.UnitOwnerKind(f.Kind),
		Name:               f.Name,
		IdentityNumber:     f.IdentityNumber,
		Gender:             toGenderPtr(f.Gender),
		Phone:              f.Phone,
		Email:              f.Email,
		Address:            f.Address,
		RegistrationNumber: f.RegistrationNumber,
		PICName:            f.PICName,
		PICIdentityNumber:  f.PICIdentityNumber,
		PICGender:          toGenderPtr(f.PICGender),
		PICPhone:           f.PICPhone,
		PICEmail:           f.PICEmail,
		Notes:              f.Notes,
		LoginEmail:         f.LoginEmail,
	}
}

func toGenderPtr(raw *string) *models.Gender {
	if raw == nil || *raw == "" {
		return nil
	}
	g := models.Gender(*raw)
	return &g
}

func mapOwnerSaveError(err error) *web.Response {
	switch {
	case errors.Is(err, actions.ErrUnitOwnerNameTaken),
		errors.Is(err, actions.ErrUnitOwnerArchived),
		errors.Is(err, actions.ErrUnitOwnerKindInvalid),
		errors.Is(err, actions.ErrUnitOwnerFieldRequired):
		return web.Invalid("name", err.Error())
	case errors.Is(err, actions.ErrOwnerLoginOtherKindAccount),
		errors.Is(err, actions.ErrOwnerLoginNotAvailable),
		errors.Is(err, actions.ErrOwnerLoginTakenByOtherOwner):
		return web.Invalid("login_email", err.Error())
	default:
		return web.Fail(err)
	}
}
