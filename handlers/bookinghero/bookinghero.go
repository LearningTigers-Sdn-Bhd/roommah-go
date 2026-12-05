package bookinghero

import (
	"errors"
	"io"
	"net/http"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

const maxHeroBytes = 2 << 20

type HeroForm struct {
	Image *web.Upload `json:"image"`
}

func (f *HeroForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Image, rule.Required,
		rule.Mimes("image/jpeg", "image/png", "image/webp"), rule.Max(maxHeroBytes/1024)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[HeroForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Image == nil {
		return web.Invalid("image", "Select a JPEG, PNG or WebP image.")
	}
	file, err := form.Image.Open()
	if err != nil {
		return web.Fail(err)
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxHeroBytes+1))
	if err != nil {
		return web.Fail(err)
	}
	if len(data) > maxHeroBytes {
		return web.Invalid("image", "Select an image smaller than 2 MB.")
	}
	mime := http.DetectContentType(data)
	if mime != "image/jpeg" && mime != "image/png" && mime != "image/webp" {
		return web.Fail(errors.New("unexpected validated image MIME type"))
	}
	prop := appmiddleware.CurrentProperty(r)
	err = actions.SaveBookingHero(r, prop, models.CurrentUser(r), data, mime)
	if err != nil {
		return web.Fail(err)
	}
	return web.Back()
}
