package adminproperties

import (
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/booking"
	"app/actions/onboarding"
	"app/features"
	"app/models"
)

type StoreProperty struct {
	Name        string  `json:"name"`
	CountryCode *string `json:"country_code" transform:"uppercase"`
	Currency    *string `json:"currency" transform:"uppercase"`
}

func (f *StoreProperty) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(200)),
		rule.Field(&f.CountryCode, rule.Size(2)),
		rule.Field(&f.Currency, rule.Size(3)),
	)
}

type propertyRow struct {
	BookingMode     models.BookingWebsiteMode `json:"booking_mode,omitempty"`
	ID              int64                     `json:"id"`
	Code            string                    `json:"code"`
	Name            string                    `json:"name"`
	City            *string                   `json:"city"`
	PartnerID       *int64                    `json:"partner_id"`
	Currency        string                    `json:"currency"`
	Status          models.Badge              `json:"status"`
	Features        map[string]bool           `json:"features"`
	GoLiveReviewURL string                    `json:"go_live_review_url,omitempty"`
	CanInviteOwner  bool                      `json:"can_invite_owner"`
}

func Index(r *web.Request) *web.Response {
	props, filters, more, err := directory(r)
	if err != nil {
		return web.Fail(err)
	}

	owned, err := ownedProperties(r)
	if err != nil {
		return web.Fail(err)
	}
	catalog := features.Catalog()
	rows := make([]propertyRow, 0, len(props))
	for i := range props {
		p := &props[i]
		flags := make(map[string]bool, len(catalog))
		for _, info := range catalog {
			active, err := feature.For(p).Active(r, info.Flag)
			if err != nil {
				return web.Fail(err)
			}
			flags[info.Name] = active
		}
		reviewURL := ""
		if p.Status == models.PropertyPendingApproval {
			reviewURL = "/admin/properties/" + p.Code + "/go-live"
		}
		var bookingMode models.BookingWebsiteMode
		if flags["booking-engine"] {
			settings, err := booking.LoadBookingWebsite(r, p.ID)
			if err != nil {
				return web.Fail(err)
			}
			bookingMode = settings.Mode
		}
		rows = append(rows, propertyRow{
			BookingMode:     bookingMode,
			ID:              p.ID,
			Code:            p.Code,
			Name:            p.Name,
			City:            p.City,
			PartnerID:       p.PartnerID,
			Currency:        p.Currency,
			Status:          p.Status.Badge(),
			Features:        flags,
			GoLiveReviewURL: reviewURL,
			CanInviteOwner:  !owned[p.ID] && p.Status != models.PropertySuspended,
		})
	}

	partners, err := model.Query[models.Partner]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Admin/Properties", inertia.Props{
		"properties": rows,
		"storeUrl":   "/admin/properties",
		"filters":    filters,
		"more":       more,
		"types":      models.PropertyTypeOptions(),
		"partners":   partners,
	})
}

func ownedProperties(r *web.Request) (map[int64]bool, error) {
	ids, err := db.Select[int64](r, `
		select distinct m.property_id from property_memberships m
		join roles r on r.id = m.role_id and r.property_id = m.property_id
		where m.deactivated_at is null and r.default_role = ?
	`, models.RoleOwner)
	result := make(map[int64]bool, len(ids))
	for _, id := range ids {
		result[id] = true
	}
	return result, err
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreProperty]()
	if err != nil {
		return web.Fail(err)
	}

	country, currency := "MY", "MYR"
	if form.CountryCode != nil {
		country = *form.CountryCode
	}
	if form.Currency != nil {
		currency = *form.Currency
	}

	prop, err := onboarding.CreateProperty(r, models.CurrentUser(r), onboarding.CreatePropertyInput{
		Name:        form.Name,
		CountryCode: country,
		Currency:    currency,
		Prefix:      "RM",
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Property %s (%s) created.", prop.Name, prop.Code))
	return web.RedirectRoute("admin.properties.index")
}
