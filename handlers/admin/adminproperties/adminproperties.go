package adminproperties

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type statusCount struct {
	Status string `json:"status"`
	Count  int64  `json:"count"`
}

type propertyRow struct {
	ID              int64        `json:"id"`
	Code            string       `json:"code"`
	Name            string       `json:"name"`
	Type            string       `json:"type"`
	City            *string      `json:"city"`
	Owner           *string      `json:"owner"`
	PartnerID       *int64       `json:"partner_id"`
	Currency        string       `json:"currency"`
	Status          models.Badge `json:"status"`
	GoLiveReviewURL string       `json:"go_live_review_url,omitempty"`
	CreatedAt       time.Time    `json:"created_at"`
}

func Index(r *web.Request) *web.Response {
	props, filters, total, err := directory(r)
	if err != nil {
		return web.Fail(err)
	}

	owners, err := ownerNames(r)
	if err != nil {
		return web.Fail(err)
	}
	rows := make([]propertyRow, 0, len(props))
	for i := range props {
		p := &props[i]
		reviewURL := ""
		if p.Status == models.PropertyPendingApproval {
			reviewURL = "/admin/properties/" + p.Code + "/go-live"
		}
		var owner *string
		if name, ok := owners[p.ID]; ok {
			owner = &name
		}
		rows = append(rows, propertyRow{
			ID: p.ID, Code: p.Code, Name: p.Name, Type: typeLabel(p), City: p.City, Owner: owner,
			PartnerID: p.PartnerID, Currency: p.Currency, Status: p.Status.Badge(),
			GoLiveReviewURL: reviewURL, CreatedAt: p.CreatedAt,
		})
	}

	counts, err := statusCounts(r)
	if err != nil {
		return web.Fail(err)
	}
	partners, err := model.Query[models.Partner]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Admin/Properties", inertia.Props{
		"properties": rows,
		"storeUrl":   "/admin/properties",
		"filters":    filters,
		"total":      total,
		"pageSize":   pageSize,
		"types":      models.PropertyTypeOptions(),
		"partners":   partners,
		"counts":     counts,
	})
}

func statusCounts(r *web.Request) ([]statusCount, error) {
	return db.Select[statusCount](r, `select status, count(*) as count from properties group by status`)
}

// ownerNames maps each property to the name of its first active owner.
func ownerNames(r *web.Request) (map[int64]string, error) {
	rows, err := db.Select[struct {
		PropertyID int64  `db:"property_id"`
		Name       string `db:"name"`
	}](r, `
		select distinct on (m.property_id) m.property_id, u.name
		from property_memberships m
		join roles ro on ro.id = m.role_id and ro.property_id = m.property_id
		join users u on u.id = m.user_id
		where m.deactivated_at is null and ro.default_role = ?
		order by m.property_id, m.id
	`, models.RoleOwner)
	result := make(map[int64]string, len(rows))
	for _, row := range rows {
		result[row.PropertyID] = row.Name
	}
	return result, err
}
