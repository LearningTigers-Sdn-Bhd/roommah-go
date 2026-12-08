package bedarchives

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/inventory"
	"app/guards"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	unitID, err := r.PathInt("unit")
	if err != nil {
		return web.Fail(err)
	}
	bedID, err := r.PathInt("bed")
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	bed, err := inventory.ArchiveBed(r, prop, models.CurrentUser(r), unitID, bedID)
	if err != nil {
		return mapArchiveError(r, prop.Code, err)
	}
	inertia.Flash(r, "toast", fmt.Sprintf("Bed %s archived.", bed.Label))
	return web.Redirect(returnURL(r, prop.Code))
}

func Destroy(r *web.Request) *web.Response {
	unitID, err := r.PathInt("unit")
	if err != nil {
		return web.Fail(err)
	}
	bedID, err := r.PathInt("bed")
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	bed, err := inventory.RestoreBed(r, prop, models.CurrentUser(r), unitID, bedID)
	if err != nil {
		return mapArchiveError(r, prop.Code, err)
	}
	inertia.Flash(r, "toast", fmt.Sprintf("Bed %s restored.", bed.Label))
	return web.Redirect(returnURL(r, prop.Code))
}

func mapArchiveError(r *web.Request, code string, err error) *web.Response {
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if errors.Is(err, inventory.ErrBedAlreadyArchived) || errors.Is(err, inventory.ErrBedRestoreBlocked) {
		inertia.Flash(r, "error", err.Error())
		return web.Redirect(returnURL(r, code))
	}
	return web.Fail(err)
}

func returnURL(r *web.Request, code string) string {
	ref := strings.TrimSpace(r.Header.Get("Referer"))
	if strings.HasPrefix(ref, "/p/"+code+"/") {
		return ref
	}
	return "/p/" + code + "/units"
}
