package platform

import (
	"context"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

type SignInRow struct {
	models.SignInEvent
	Name  *string `json:"name"`
	Email *string `json:"email"`
	IP    string  `json:"ip"`
}

func SignInDirectory(ctx context.Context, userID int64, result models.SignInResult, page int) ([]SignInRow, bool, error) {
	rows, err := db.Select[SignInRow](ctx, `
		select e.*,u.name,u.email from sign_in_events e left join users u on u.id=e.user_id
		where (?::bigint=0 or e.user_id=?) and (?='' or e.result=?)
		order by e.occurred_at desc,e.id desc limit 26 offset ?
	`, userID, userID, result, result, int64(page-1)*25)
	if err != nil {
		return nil, false, err
	}
	more := len(rows) > 25
	rows = rows[:min(25, len(rows))]
	for i := range rows {
		if rows[i].EncryptedIP != "" {
			rows[i].IP, err = crypt.DecryptString(ctx, rows[i].EncryptedIP)
			if err != nil {
				return nil, false, err
			}
		}
	}
	return rows, more, nil
}

func PruneSignIns(ctx context.Context) error {
	_, err := db.Exec(ctx, "delete from sign_in_events where occurred_at < ?", date.Now(ctx).AddDate(0, 0, -90))
	return err
}
