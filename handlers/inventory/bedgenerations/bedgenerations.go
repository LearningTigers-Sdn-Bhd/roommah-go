package bedgenerations

import (
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/inventory"
	"app/guards"
	"app/models"
)

type GenerateBedsForm struct {
	Count   int     `json:"count"`
	Prefix  string  `json:"prefix"`
	UnitIDs []int64 `json:"unit_ids"`
}

func (f *GenerateBedsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Count, rule.Required, rule.Min(1), rule.Max(inventory.MaxGeneratedBeds)),
		rule.Field(&f.Prefix, rule.Max(10)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[GenerateBedsForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	created, err := inventory.GenerateBeds(r, prop, models.CurrentUser(r), inventory.GenerateBedsInput{
		Count:   form.Count,
		Prefix:  form.Prefix,
		UnitIDs: form.UnitIDs,
	})
	if err != nil {
		switch {
		case errors.Is(err, inventory.ErrBedGenerateCountInvalid):
			return web.Invalid("count", err.Error())
		case errors.Is(err, inventory.ErrBedGeneratePrefixInvalid):
			return web.Invalid("prefix", err.Error())
		case errors.Is(err, inventory.ErrBedGenerateUnitsInvalid):
			return web.Invalid("unit_ids", err.Error())
		case errors.Is(err, inventory.ErrNoDormUnitsWithoutBeds):
			inertia.Flash(r, "error", err.Error())
			return web.Redirect(returnURL(r, prop.Code))
		default:
			return web.Fail(err)
		}
	}
	noun := "beds"
	if len(created) == 1 {
		noun = "bed"
	}
	inertia.Flash(r, "toast", fmt.Sprintf("%d %s added.", len(created), noun))
	return web.Redirect(returnURL(r, prop.Code))
}

func returnURL(r *web.Request, code string) string {
	ref := strings.TrimSpace(r.Header.Get("Referer"))
	if strings.HasPrefix(ref, "/p/"+code+"/") {
		return ref
	}
	return "/p/" + code + "/units"
}
