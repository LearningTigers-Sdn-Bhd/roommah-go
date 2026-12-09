package transportjobs

import (
	"go.laravel.com/web"

	"app/actions/transport"
	"app/guards"
	"app/handlers/transport/transporthttp"
	"app/models"
)

type jobForm struct {
	transport.JobInput
	Mode models.TransportMode `json:"mode"`
}

func Store(r *web.Request) *web.Response { return save(r, 0) }

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("run")
	if err != nil {
		return web.Fail(err)
	}
	return save(r, id)
}

func save(r *web.Request, id int64) *web.Response {
	input, err := r.Bind[jobForm]()
	if err != nil {
		return web.Fail(err)
	}
	job, err := transport.SaveJob(r, guards.CurrentProperty(r), models.CurrentUser(r), input.Mode, id, input.JobInput)
	return transporthttp.BoardRedirect(r, job.Mode, job.Date, err)
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("run")
	if err != nil {
		return web.Fail(err)
	}
	if err := transport.DeleteJob(r, guards.CurrentProperty(r), models.CurrentUser(r), id); err != nil {
		return transporthttp.Fail(err)
	}
	return web.Back()
}
