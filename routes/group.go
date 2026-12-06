package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/routing"

	"app/handlers/group/groupreservationpeeks"
	"app/handlers/group/groupviews"
)

func registerGroupRoutes(r *routing.Router) {
	r.Prefix("/g/{group}").Middleware(auth.RequireVerifiedEmail{}).Group(func(r *routing.Router) {
		r.Get("", groupviews.Show).Name("group.index")
		r.Get("/peek/{code}/{stay}", groupreservationpeeks.Show).Name("group.peek")
		r.Get("/{surface}", groupviews.Show).Name("group.show")
		r.Post("/{surface}/export", groupviews.Store).Name("group.export")
	})
}
