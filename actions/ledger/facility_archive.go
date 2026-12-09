package ledger

import (
	"context"
	"database/sql"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

func ArchiveFacility(ctx context.Context, prop *models.Property, actor *models.User, kind models.FacilityKind, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		facility, err := lockFacility(ctx, prop.ID, id)
		if db.IsNotFound(err) || FacilityRefusalCode(err) == "facility_not_found" {
			return sql.ErrNoRows
		}
		if err != nil {
			return err
		}
		if facility.Kind != kind || facility.ArchivedAt != nil {
			return sql.ErrNoRows
		}
		if used, err := facilityHasUpcomingBookings(ctx, prop, id); err != nil || used {
			return firstErr(err, ErrFacilityHasLive)
		}
		if _, err := db.Exec(ctx, "update facilities set active = false, archived_at = now(), updated_at = now() where property_id = ? and id = ?", prop.ID, id); err != nil {
			return err
		}
		item, err := model.Query[models.ChargeItem]().WhereEq("property_id", prop.ID).WhereEq("id", facility.ChargeItemID).First(ctx)
		if err != nil {
			return err
		}
		item.Active = false
		if err := model.Save(ctx, &item); err != nil {
			return err
		}
		return core.LogActivity(ctx, &prop.ID, actor, "facility.archived", "facility", id, map[string]any{"name": facility.Name})
	})
}
