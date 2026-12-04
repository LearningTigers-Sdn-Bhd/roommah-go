package stayprecheckinlinks

import (
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type LinkForm struct {
	SendEmail bool `json:"send_email"`
}

func Store(r *web.Request) *web.Response {
	stayID, err := r.PathInt("stay")
	if err != nil {
		return web.Fail(err)
	}
	form, _ := r.Bind[LinkForm]()
	prop := appmiddleware.CurrentProperty(r)

	stay, err := model.Query[models.Stay]().WhereEq("id", stayID).WhereEq("property_id", prop.ID).First(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	link, err := actions.BuildGuestPreCheckInURL(r, prop, stay.ID)
	if err != nil {
		return web.Fail(err)
	}

	if form.SendEmail {
		_, err = actions.QueueGuestEmail(r, prop, models.CurrentUser(r), stay.ID, models.EmailPreArrival, actions.GuestEmailOptions{
			ActionLabel: "Complete online pre-check-in",
			ActionURL:   link,
		})
		if err != nil {
			if errors.Is(err, actions.ErrGuestHasNoEmail) {
				return web.Invalid("send_email", err.Error())
			}
			return web.Fail(err)
		}
		inertia.Flash(r, "toast", "Pre-check-in link queued to guest.")
	} else {
		inertia.Flash(r, "toast", "Pre-check-in link generated.")
	}

	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"url": link})
	}
	return web.Redirect("/p/" + prop.Code + "/stays/" + strconv.FormatInt(stay.ID, 10) + "/registration-card")
}
