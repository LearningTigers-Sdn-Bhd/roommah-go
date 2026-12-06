package adminsignins

import (
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/platform"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	query := r.URL.Query()
	user, _ := strconv.ParseInt(query.Get("user"), 10, 64)
	page, _ := strconv.Atoi(query.Get("page"))
	page = max(1, min(page, 100000))
	result := models.SignInResult(query.Get("result"))
	rows, more, err := platform.SignInDirectory(r, user, result, page)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Admin/SignIns", inertia.Props{
		"events": rows, "user": user, "result": result, "page": page, "more": more,
	})
}
