// Package events lists, creates, shows and updates non-room events.
package events

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/facilities/facilityresponses"
	"app/models"
)

type IndexQuery struct {
	Search string `json:"search"`
	Status string `json:"status"`
	Month  string `json:"month"`
}

type Form struct {
	Name           string    `json:"name"`
	StartsOn       date.Date `json:"starts_on"`
	EndsOn         date.Date `json:"ends_on"`
	Status         string    `json:"status"`
	PayerGuestID   *int64    `json:"payer_guest_id"`
	PayerCompanyID *int64    `json:"payer_company_id"`
	NewGuestName   string    `json:"new_guest_name"`
	NewGuestPhone  *string   `json:"new_guest_phone"`
	Notes          *string   `json:"notes"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(150)),
		rule.Field(&f.StartsOn, rule.Required),
		rule.Field(&f.EndsOn, rule.Required),
		rule.Field(&f.Status, rule.In("", "tentative", "confirmed")),
		rule.Field(&f.NewGuestName, rule.Max(200)),
		rule.Field(&f.NewGuestPhone, rule.Max(40)),
		rule.Field(&f.Notes, rule.Max(2000)),
	)
}

func (f Form) input() ledger.EventInput {
	return ledger.EventInput{
		Name: f.Name, StartsOn: f.StartsOn, EndsOn: f.EndsOn, Status: models.EventStatus(f.Status),
		PayerGuestID: f.PayerGuestID, PayerCompanyID: f.PayerCompanyID,
		NewGuestName: f.NewGuestName, NewGuestPhone: f.NewGuestPhone, Notes: f.Notes,
	}
}

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	q, _ := r.Query[IndexQuery]()
	month := q.Month
	if month == "" {
		month = "this_month"
	}
	from, to := monthBounds(prop.BusinessDate, month)
	rows, err := ledger.EventRows(r, prop.ID, ledger.EventFilter{
		Search: q.Search, Status: models.EventStatus(q.Status), From: from, To: to,
	})
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Events/Index", inertia.Props{
		"events":        rows,
		"filters":       map[string]string{"search": q.Search, "status": q.Status, "month": month},
		"statusOptions": models.EventStatusOptions(),
		"currency":      prop.Currency,
		"canManage":     guards.HasPermission(r, models.PermEventsManage),
		"baseUrl":       facilityresponses.Base(r) + "/events",
	})
}

func Create(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	guests, companies, err := payerOptions(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Events/Create", inertia.Props{
		"businessDate": prop.BusinessDate.String(),
		"guests":       guests,
		"companies":    companies,
		"canCompany":   guards.HasPermission(r, models.PermCompanyView),
		"urls": map[string]string{
			"index": facilityresponses.Base(r) + "/events",
			"store": facilityresponses.Base(r) + "/events",
		},
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	event, err := ledger.CreateEvent(r, guards.CurrentProperty(r), models.CurrentUser(r), form.input())
	return facilityresponses.Respond(r, err, facilityresponses.Base(r)+"/events/"+facilityresponses.ID(event.ID), "Event "+event.Number+" created.")
}

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("event")
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	event, err := ledger.FindEvent(r, prop.ID, id)
	if err != nil {
		return facilityresponses.Respond(r, err, "", "")
	}
	props, err := buildEventShowProps(r, prop, event)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Events/Show", props)
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("event")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	event, err := ledger.UpdateEvent(r, guards.CurrentProperty(r), models.CurrentUser(r), id, form.input())
	return facilityresponses.Respond(r, err, facilityresponses.Base(r)+"/events/"+facilityresponses.ID(id), event.Name+" saved.")
}
