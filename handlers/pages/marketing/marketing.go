package marketing

import "go.laravel.com/web"

func Features(r *web.Request) *web.Response { return web.Redirect("/#features") }

func Pricing(r *web.Request) *web.Response { return web.Redirect("/#pricing") }
