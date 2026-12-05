package bookinggalleries

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

func StaffImage(r *web.Request) *web.Response {
	return imageResponse(r, appmiddleware.CurrentProperty(r).ID, false)
}

func PublicImage(r *web.Request) *web.Response {
	prop, err := model.Query[models.Property]().WhereEq("code", strings.ToUpper(r.PathValue("code"))).First(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	if _, err := actions.OnlineBookingWebsite(r, &prop); err != nil {
		if errors.Is(err, actions.ErrBookingOffline) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	return imageResponse(r, prop.ID, true)
}

func imageResponse(r *web.Request, propertyID int64, public bool) *web.Response {
	unitID, photoID := photoIDs(r)
	image, err := actions.LoadBookingUnitImage(r, propertyID, unitID, photoID, public)
	if err != nil {
		return photoError(err)
	}
	cache := "private, no-store"
	if public {
		cache = "public, no-cache"
	}
	return web.Text(string(image.Image)).WithHeader("Content-Type", image.MIME).
		WithHeader("X-Content-Type-Options", "nosniff").WithHeader("Cache-Control", cache)
}

func photoIDs(r *web.Request) (int64, int64) {
	unitID, _ := strconv.ParseInt(r.PathValue("unitType"), 10, 64)
	photoID, _ := strconv.ParseInt(r.PathValue("photo"), 10, 64)
	return unitID, photoID
}
