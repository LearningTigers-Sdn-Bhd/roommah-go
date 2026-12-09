package transportnotes

import (
	"go.laravel.com/web"

	"app/actions/transport"
	"app/guards"
	"app/handlers/transport/transporthttp"
	"app/models"
)

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("leg")
	if err != nil {
		return web.Fail(err)
	}
	input, err := r.Bind[struct {
		Note *string `json:"note"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	if err := transport.SetLegNote(r, guards.CurrentProperty(r), models.CurrentUser(r), id, input.Note); err != nil {
		return transporthttp.Fail(err)
	}
	return web.Back()
}
