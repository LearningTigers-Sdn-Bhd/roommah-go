package registrationcardvoids

import (
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/guestapp"
	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type VoidForm struct {
	Reason string `json:"reason"`
}

func (f *VoidForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason, rule.Required, rule.Max(500)),
	)
}

func Store(r *web.Request) *web.Response {
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	cardID, err := r.PathInt("card")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[VoidForm]()
	if err != nil {
		return web.Fail(err)
	}

	prop := guards.CurrentProperty(r)
	if _, err := guestapp.VoidRegistrationCard(r, prop, models.CurrentUser(r), stayID, cardID, form.Reason); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, ledger.ErrVoidReasonRequired) || errors.Is(err, guestapp.ErrCardAlreadyVoid) {
			return web.Invalid("reason", err.Error())
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Registration card voided.")
	return web.Redirect("/p/" + prop.Code + "/stays/" + strconv.FormatInt(stayID, 10) + "/registration-card")
}
