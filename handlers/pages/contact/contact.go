package contact

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/platform"
	"app/models"
)

type enquiryForm struct {
	PropertyName string  `json:"property_name"`
	Location     string  `json:"location"`
	Name         string  `json:"name"`
	Email        string  `json:"email" transform:"lowercase"`
	Phone        string  `json:"phone"`
	UnitCount    int     `json:"unit_count"`
	Message      string  `json:"message"`
	Website      *string `json:"website"`
}

func (f *enquiryForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PropertyName, rule.Required, rule.Max(150)),
		rule.Field(&f.Location, rule.Required, rule.Max(255)),
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Phone, rule.Required, rule.Max(40), rule.Regex(`^\+?[0-9 ()-]*[0-9][0-9 ()-]*$`)),
		rule.Field(&f.UnitCount, rule.Required, rule.Min(1), rule.Max(9999)),
		rule.Field(&f.Message, rule.Required, rule.Max(2000)),
	)
}

func Show(r *web.Request) *web.Response {
	return inertia.Render("Public/Contact")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[enquiryForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Website != nil && *form.Website != "" {
		return web.Invalid("website", "Leave this field empty.")
	}
	enquiry := models.ContactEnquiry{
		PropertyName: form.PropertyName, Location: form.Location, Name: form.Name, Email: form.Email,
		Phone: form.Phone, UnitCount: form.UnitCount, Message: form.Message, Status: models.EnquiryNew,
	}
	if err := model.Create(r, &enquiry); err != nil {
		return web.Fail(err)
	}
	if err := platform.NotifyContactEnquiry(r, &enquiry); err != nil {
		r.Report(err)
	}
	inertia.Flash(r, "contactSent", true)
	return web.Redirect("/contact")
}
