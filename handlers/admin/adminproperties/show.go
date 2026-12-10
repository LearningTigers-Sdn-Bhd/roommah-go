package adminproperties

import (
	"net/http"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/booking"
	"app/features"
	"app/models"
)

type ownerRow struct {
	Name   string `json:"name"`
	Email  string `json:"email"`
	Active bool   `json:"active"`
}

type activityRow struct {
	Event  string    `json:"event"`
	Causer *string   `json:"causer"`
	At     time.Time `json:"at"`
}

type propertyStats struct {
	Units    int64 `json:"units"`
	Staff    int64 `json:"staff"`
	InHouse  int64 `json:"in_house"`
	Upcoming int64 `json:"upcoming"`
}

type propertyDetail struct {
	ID                 int64        `json:"id"`
	Code               string       `json:"code"`
	Name               string       `json:"name"`
	Status             models.Badge `json:"status"`
	Type               string       `json:"type"`
	CountryCode        string       `json:"country_code"`
	Currency           string       `json:"currency"`
	City               *string      `json:"city"`
	Address            string       `json:"address"`
	ContactEmail       *string      `json:"contact_email"`
	ContactPhone       *string      `json:"contact_phone"`
	LegalName          *string      `json:"legal_name"`
	RegistrationNumber *string      `json:"registration_number"`
	About              *string      `json:"about"`
	BusinessDate       string       `json:"business_date"`
	CreatedAt          time.Time    `json:"created_at"`
	OnboardingStarted  *time.Time   `json:"onboarding_started_at"`
	WentLiveAt         *time.Time   `json:"went_live_at"`
	SuspendedAt        *time.Time   `json:"suspended_at"`
	SuspendedFrom      string       `json:"suspended_from"`
}

// Show is the platform admin's single page for one property.
func Show(r *web.Request) *web.Response {
	code := strings.ToUpper(strings.TrimSpace(r.PathValue("code")))
	p, err := model.Query[models.Property]().WhereEq("code", code).First(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	shell, err := BuildShell(r, &p)
	if err != nil {
		return web.Fail(err)
	}
	owners, err := db.Select[ownerRow](r, `
		select distinct u.name, u.email, m.deactivated_at is null as active
		from property_memberships m
		join roles ro on ro.id = m.role_id and ro.property_id = m.property_id
		join users u on u.id = m.user_id
		where m.property_id = ? and ro.default_role = ? order by u.name, u.email`, p.ID, models.RoleOwner)
	if err != nil {
		return web.Fail(err)
	}
	stats, err := loadStats(r, &p)
	if err != nil {
		return web.Fail(err)
	}
	activity, err := db.Select[activityRow](r, `
		select a.event, u.name as causer, a.created_at as at from activity_logs a
		left join users u on u.id = a.causer_id
		where a.property_id = ? order by a.id desc limit 8`, p.ID)
	if err != nil {
		return web.Fail(err)
	}
	engineOn, mode, err := bookingEngine(r, &p)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/PropertyShow", inertia.Props{
		"shell":         shell,
		"property":      detail(&p),
		"owners":        owners,
		"stats":         stats,
		"activity":      activity,
		"bookingEngine": map[string]any{"enabled": engineOn, "mode": mode},
	})
}

func typeLabel(p *models.Property) string {
	if p.PropertyType == nil {
		return ""
	}
	for _, option := range models.PropertyTypeOptions() {
		if option.Value == string(*p.PropertyType) {
			return option.Label
		}
	}
	return string(*p.PropertyType)
}

func detail(p *models.Property) propertyDetail {
	kind := typeLabel(p)
	var parts []string
	for _, part := range []*string{p.AddressLine1, p.City, p.PostalCode, p.StateCode} {
		if part != nil && strings.TrimSpace(*part) != "" {
			parts = append(parts, strings.TrimSpace(*part))
		}
	}
	from := ""
	if p.SuspendedFromStatus != nil {
		from = p.SuspendedFromStatus.Label()
	}
	return propertyDetail{
		ID: p.ID, Code: p.Code, Name: p.Name, Status: p.Status.Badge(), Type: kind,
		CountryCode: p.CountryCode, Currency: p.Currency, City: p.City, Address: strings.Join(parts, ", "),
		ContactEmail: p.ContactEmail, ContactPhone: p.ContactPhone, LegalName: p.LegalName,
		RegistrationNumber: p.RegistrationNumber, About: p.About, BusinessDate: p.BusinessDate.String(),
		CreatedAt: p.CreatedAt, OnboardingStarted: p.OnboardingStartedAt, WentLiveAt: p.WentLiveAt,
		SuspendedAt: p.SuspendedAt, SuspendedFrom: from,
	}
}

func loadStats(r *web.Request, p *models.Property) (propertyStats, error) {
	rows, err := db.Select[propertyStats](r, `select
		(select count(*) from units where property_id = ? and status <> 'archived') as units,
		(select count(distinct user_id) from property_memberships where property_id = ? and deactivated_at is null) as staff,
		(select count(*) from stays where property_id = ? and status = 'checked_in') as in_house,
		(select count(*) from stays where property_id = ? and status = 'confirmed' and arrival_date >= ?) as upcoming`,
		p.ID, p.ID, p.ID, p.ID, p.BusinessDate)
	if err != nil || len(rows) == 0 {
		return propertyStats{}, err
	}
	return rows[0], nil
}

func bookingEngine(r *web.Request, p *models.Property) (bool, models.BookingWebsiteMode, error) {
	for _, info := range features.Catalog() {
		if info.Name != "booking-engine" {
			continue
		}
		active, err := feature.For(p).Active(r, info.Flag)
		if err != nil || !active {
			return false, "", err
		}
		settings, err := booking.LoadBookingWebsite(r, p.ID)
		return true, settings.Mode, err
	}
	return false, "", nil
}
