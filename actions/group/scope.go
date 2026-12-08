package group

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

var ErrNotFound = errors.New("property group or permitted property not found")

type Scope struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	properties []PropertyAccess
}

type PropertyAccess struct {
	ID           int64     `json:"id"`
	Code         string    `json:"code"`
	Name         string    `json:"name"`
	Currency     string    `json:"currency"`
	BusinessDate date.Date `json:"businessDate"`
	Reports      bool      `json:"-"`
	Reservations bool      `json:"-"`
	Guests       bool      `json:"-"`
}

func (p PropertyAccess) Property() models.Property {
	return models.Property{ID: p.ID, Code: p.Code, Name: p.Name, Currency: p.Currency, BusinessDate: p.BusinessDate, Status: models.PropertyLive}
}

func Find(ctx context.Context, userID, groupID int64) (Scope, error) {
	properties, err := db.Select[PropertyAccess](ctx, `
		select p.id,p.code,p.name,p.currency,p.business_date,
			(coalesce(r.default_role='owner',false) or bool_or(coalesce(rp.permission='reports.view',false))) as reports,
			(coalesce(r.default_role='owner',false) or bool_or(coalesce(rp.permission='reservations.view',false))) as reservations,
			(coalesce(r.default_role='owner',false) or bool_or(coalesce(rp.permission='guests.view',false))) as guests
		from properties p join property_memberships pm on pm.property_id=p.id
		join roles r on r.id=pm.role_id and r.property_id=p.id
		join users u on u.id=pm.user_id and u.deactivated_at is null and not u.is_unit_owner and not u.is_company_user
		left join role_permissions rp on rp.role_id=r.id and rp.permission in ('reports.view','reservations.view','guests.view')
		where p.property_group_id=? and p.status='live' and pm.user_id=? and pm.deactivated_at is null
		group by p.id,r.default_role order by p.name,p.id
	`, groupID, userID)
	if err != nil {
		return Scope{}, err
	}
	if len(properties) < 2 {
		return Scope{}, ErrNotFound
	}
	name, err := db.SelectOne[string](ctx, "select name from property_groups where id=?", groupID)
	return Scope{ID: groupID, Name: name, properties: properties}, err
}

func (s Scope) Allowed(perm models.Permission, code string) []PropertyAccess {
	out := make([]PropertyAccess, 0, len(s.properties))
	for _, p := range s.properties {
		if code != "" && p.Code != code {
			continue
		}
		if (perm == models.PermReportsView && p.Reports) || (perm == models.PermReservationsView && p.Reservations) {
			out = append(out, p)
		}
	}
	return out
}

func (s Scope) DashboardProperties() []PropertyAccess {
	out := make([]PropertyAccess, 0, len(s.properties))
	for _, p := range s.properties {
		if p.Reports || p.Reservations {
			out = append(out, p)
		}
	}
	return out
}
