package stays

import (
	"go.laravel.com/db"
	"go.laravel.com/web"
)

type stayOwnerOption struct {
	ID     int64  `json:"id"`
	UnitID int64  `json:"unitId"`
	Name   string `json:"name"`
}

func stayOwnerOptions(r *web.Request, propertyID int64) ([]stayOwnerOption, error) {
	return db.Select[stayOwnerOption](r, `
		select distinct o.id,o.name,op.unit_id from unit_owners o
		join unit_ownership_shares s on s.unit_owner_id=o.id and s.property_id=o.property_id
		join unit_ownership_periods op on op.id=s.period_id and op.property_id=o.property_id
		where o.property_id=? and o.archived_at is null order by o.name,o.id,op.unit_id
	`, propertyID)
}
