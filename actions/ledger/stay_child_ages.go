package ledger

import (
	"context"

	"go.laravel.com/db"
)

func StayChildAges(ctx context.Context, propertyID, stayID int64) ([]int, error) {
	return db.Select[int](ctx, `select c.age from stay_child_ages c join stays s on s.id = c.stay_id
		where s.property_id = ? and s.id = ? order by c.position`, propertyID, stayID)
}

func writeStayChildAges(ctx context.Context, stayID int64, ages []int) error {
	for position, age := range ages {
		if _, err := db.Exec(ctx, `insert into stay_child_ages (stay_id, position, age) values (?, ?, ?)`, stayID, position, age); err != nil {
			return err
		}
	}
	return nil
}
