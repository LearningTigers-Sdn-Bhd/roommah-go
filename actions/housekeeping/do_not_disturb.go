package housekeeping

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/actions/core"
	"app/models"
)

func SetDoNotDisturb(ctx context.Context, prop *models.Property, actor *models.User, unitID int64, on bool) error {
	var wanted *date.Date
	if on {
		wanted = &prop.BusinessDate
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		same, err := db.SelectOne[bool](ctx, `
			select do_not_disturb_on is not distinct from ?::date
			from units where property_id = ? and id = ? and archived_at is null
			for update
		`, wanted, prop.ID, unitID)
		if err != nil || same {
			return err
		}
		if _, err := db.Exec(ctx, `
			update units set do_not_disturb_on = ?, updated_at = ?
			where property_id = ? and id = ?
		`, wanted, date.Now(ctx), prop.ID, unitID); err != nil {
			return err
		}
		return core.LogActivity(ctx, &prop.ID, actor, "unit.do_not_disturb_changed", "unit", unitID, map[string]any{
			"do_not_disturb": on,
			"business_date":  prop.BusinessDate.String(),
		})
	})
}
