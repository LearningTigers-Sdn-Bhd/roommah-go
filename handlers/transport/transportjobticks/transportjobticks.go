package transportjobticks

import (
	"go.laravel.com/web"

	"app/actions/transport"
	"app/guards"
	"app/handlers/transport/transporthttp"
	"app/models"
)

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("run")
	if err != nil {
		return web.Fail(err)
	}
	input, err := r.Bind[struct {
		Done *bool `json:"done"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	if input.Done == nil {
		return web.Invalid("done", "Choose whether the job is done.")
	}
	if err := transport.SetJobDone(r, guards.CurrentProperty(r), models.CurrentUser(r), id, *input.Done); err != nil {
		return transporthttp.Fail(err)
	}
	return web.Back()
}
