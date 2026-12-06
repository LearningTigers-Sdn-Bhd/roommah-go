package adminenquiries

import (
	"strconv"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/platform"
	"app/models"
)

type statusForm struct {
	Status models.EnquiryStatus `json:"status"`
}

func (f *statusForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Status, rule.Required, rule.In(models.EnquiryNew, models.EnquiryContacted, models.EnquiryClosed)))
}

func Index(r *web.Request) *web.Response {
	params := r.URL.Query()
	page, _ := strconv.Atoi(params.Get("page"))
	page = max(1, min(page, 100000))
	status, search := params.Get("status"), strings.TrimSpace(params.Get("search"))
	query := model.Query[models.ContactEnquiry]().OrderByDesc("created_at").OrderByDesc("id")
	if status != "" {
		query = query.WhereEq("status", status)
	}
	if search != "" {
		needle := "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(search) + "%"
		query = query.WhereRaw("(property_name ilike ? or email ilike ? or name ilike ? or location ilike ?)", needle, needle, needle, needle)
	}
	rows, err := query.Limit(26).Offset((page - 1) * 25).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Admin/Enquiries", inertia.Props{"enquiries": rows[:min(25, len(rows))], "page": page, "more": len(rows) > 25, "status": status, "search": search})
}

func Show(r *web.Request) *web.Response {
	id, _ := strconv.ParseInt(r.PathValue("enquiry"), 10, 64)
	enquiry, err := model.Find[models.ContactEnquiry](r, id)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Admin/Enquiry", inertia.Props{"enquiry": enquiry})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[statusForm]()
	if err != nil {
		return web.Fail(err)
	}
	id, _ := strconv.ParseInt(r.PathValue("enquiry"), 10, 64)
	if err := platform.UpdateEnquiryStatus(r, id, form.Status, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	return web.Back()
}
