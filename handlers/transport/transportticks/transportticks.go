package transportticks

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
		Ticked *bool `json:"ticked"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	if input.Ticked == nil {
		return web.Invalid("ticked", "Choose whether the trip is complete.")
	}
	if err := transport.SetLegTicks(r, guards.CurrentProperty(r), models.CurrentUser(r), []int64{id}, *input.Ticked); err != nil {
		return transporthttp.Fail(err)
	}
	return web.Back()
}
