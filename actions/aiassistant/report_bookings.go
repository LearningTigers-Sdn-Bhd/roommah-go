package aiassistant

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

func usageBookings(ctx context.Context, prop *models.Property, startUTC, endUTC time.Time) ([]UsageBookingRow, numeric.Decimal, error) {
	type row struct {
		ID        int64             `db:"id"`
		Reference string            `db:"reference"`
		Status    models.StayStatus `db:"status"`
		CreatedAt time.Time         `db:"created_at"`
		UnitTotal numeric.Decimal   `db:"unit_total"`
	}
	rows, err := db.Select[row](ctx, `
		select s.id, s.reference, s.status, s.created_at,
		       coalesce((select sum(sn.amount) from stay_nights sn where sn.stay_id = s.id), 0) as unit_total
		from stays s
		where s.property_id = ?
		  and s.id in (
			select distinct stay_id from ai_turns
			where property_id = ? and stay_id is not null and created_at >= ? and created_at < ?
		  )
		order by s.created_at asc, s.id asc
	`, prop.ID, prop.ID, startUTC, endUTC)
	if err != nil {
		return nil, numeric.Decimal{}, err
	}
	loc := core.PropertyLocation(ctx, prop.ID)
	out := make([]UsageBookingRow, 0, len(rows))
	var sum numeric.Decimal
	for _, r := range rows {
		sum = sum.Add(r.UnitTotal)
		out = append(out, UsageBookingRow{
			ID:        r.ID,
			Reference: r.Reference,
			Status:    r.Status.Badge(),
			BookedAt:  r.CreatedAt.In(loc).Format("2006-01-02"),
			UnitTotal: r.UnitTotal.Round(2).String(),
			URL:       "/p/" + prop.Code + "/stays/" + strconv.FormatInt(r.ID, 10),
		})
	}
	return out, sum, nil
}
