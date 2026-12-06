package marketing

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Features(r *web.Request) *web.Response { return inertia.Render("Public/Features") }

func Pricing(r *web.Request) *web.Response { return inertia.Render("Public/Pricing") }
