package guestrequests

import (
	"errors"
	"net/http"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/core"
	requests "app/actions/guestrequests"
	"app/guards"
	"app/models"
)

type listQuery struct {
	Status  string `json:"status"`
	Request int64  `json:"request"`
	Page    int    `json:"page"`
}

type intakeForm struct {
	StayID  *int64                    `json:"stay_id"`
	UnitID  *int64                    `json:"unit_id"`
	Type    models.GuestRequestType   `json:"type"`
	Source  models.GuestRequestSource `json:"source"`
	Details string                    `json:"details"`
}

func (f *intakeForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.StayID, rule.Min(1)), rule.Field(&f.UnitID, rule.Min(1)),
		rule.Field(&f.Details, rule.Required, rule.Max(1000)))
}

func Index(r *web.Request) *web.Response {
	p := guards.CurrentProperty(r)
	q, _ := r.Query[listQuery]()
	if q.Status == "" {
		q.Status = "active"
	}
	if q.Page <= 0 || q.Page > 10000 {
		q.Page = 1
	}
	rows, err := requests.Queue(r, p, q.Status, q.Request, (q.Page-1)*50)
	if err != nil {
		return web.Fail(err)
	}
	manage := guards.HasPermission(r, models.PermGuestRequestsManage)
	props := inertia.Props{
		"rows": rows[:min(50, len(rows))], "status": q.Status, "focus": q.Request, "page": q.Page, "more": len(rows) > 50,
		"canManage": manage, "canResolve": guards.HasPermission(r, models.PermGuestRequestsResolve),
		"url": "/p/" + p.Code + "/requests", "typeOptions": models.GuestRequestTypeOptions(false),
		"sourceOptions": models.GuestRequestSourceOptions(),
	}
	if manage {
		if err := loadChoices(r, p, props); err != nil {
			return web.Fail(err)
		}
	}
	return inertia.Render("Guests/Requests", props)
}

type choice struct {
	ID    int64
	Label string
}

func loadChoices(r *web.Request, p *models.Property, props inertia.Props) error {
	units, err := db.Select[choice](r, "select id,name as label from units where property_id=? and archived_at is null order by name,id", p.ID)
	if err != nil {
		return err
	}
	stays, err := db.Select[choice](r, `select id,reference as label from stays where property_id=? and status in ('checked_in','checked_out')
		order by case when status='checked_in' then 0 else 1 end,departure_date desc,id desc limit 100`, p.ID)
	if err != nil {
		return err
	}
	staff, err := core.ActiveStaffWithPermission(r, p.ID, models.PermGuestRequestsResolve, nil)
	if err != nil {
		return err
	}
	assignees := make([]models.EnumOption, 0, len(staff))
	for _, u := range staff {
		assignees = append(assignees, models.EnumOption{Value: strconv.FormatInt(u.ID, 10), Label: u.Name})
	}
	props["units"], props["stays"], props["assignees"] = options(units), options(stays), assignees
	return nil
}

func options(choices []choice) []models.EnumOption {
	out := make([]models.EnumOption, 0, len(choices))
	for _, c := range choices {
		out = append(out, models.EnumOption{Value: strconv.FormatInt(c.ID, 10), Label: c.Label})
	}
	return out
}

func Store(r *web.Request) *web.Response {
	f, err := r.Validate[intakeForm]()
	if err != nil {
		return web.Fail(err)
	}
	p := guards.CurrentProperty(r)
	_, err = requests.Open(r, p, models.CurrentUser(r), requests.Intake{
		StayID: f.StayID, UnitID: f.UnitID, Type: f.Type, Source: f.Source, Details: f.Details,
	})
	if err != nil {
		return intakeError(err)
	}
	inertia.Flash(r, "toast", "Request opened.")
	return web.Redirect("/p/" + p.Code + "/requests")
}

func intakeError(err error) *web.Response {
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	for _, expected := range []error{requests.ErrDetails, requests.ErrType, requests.ErrSource, requests.ErrLocation, requests.ErrStayStatus, requests.ErrUnitMismatch} {
		if errors.Is(err, expected) {
			return web.Invalid("details", err.Error())
		}
	}
	return web.Fail(err)
}
