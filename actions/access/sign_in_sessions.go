package access

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// sessionListDays matches how long a "remember me" sign-in can stay open.
const sessionListDays = 30

// SignInSession is one open sign-in of the user, for the account security page.
type SignInSession struct {
	ID           int64     `json:"id"`
	Browser      string    `json:"browser"`
	OS           string    `json:"os"`
	OccurredAt   time.Time `json:"occurredAt" db:"occurred_at"`
	LastActiveAt time.Time `json:"lastActiveAt" db:"last_active_at"`
	Current      bool      `json:"current" db:"-"`
}

// OpenSignInSessions lists the user's sign-ins that have not signed out and were active in the last 30 days.
func OpenSignInSessions(ctx context.Context, userID, currentID int64) ([]SignInSession, error) {
	rows, err := db.Select[SignInSession](ctx, `select id, browser, os, occurred_at, last_active_at from sign_in_events
		where user_id = ? and result = 'succeeded' and signed_out_at is null and last_active_at > ?
		order by last_active_at desc, id desc limit 20`, userID, date.Now(ctx).AddDate(0, 0, -sessionListDays))
	for i := range rows {
		rows[i].Current = rows[i].ID == currentID
	}
	return rows, err
}

// EndOtherSignInSessions marks every other open sign-in of the user as signed out. The caller has already rotated
// the password fingerprint, which is what actually logs those devices out.
func EndOtherSignInSessions(ctx context.Context, userID, currentID int64) error {
	_, err := db.Exec(ctx, `update sign_in_events set signed_out_at = ? where user_id = ? and id <> ? and result = 'succeeded'
		and signed_out_at is null`, date.Now(ctx), userID, currentID)
	return err
}
