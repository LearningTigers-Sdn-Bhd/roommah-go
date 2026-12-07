package guards

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/web"
)

const (
	signInEventKey   = "sign_in_log.event_id"
	signInTouchedKey = "sign_in_log.touched_at"
	// touchEverySeconds keeps a busy page from writing the sign-in row on every request.
	touchEverySeconds = 60
)

// TouchSignInSession moves the last active time of a signed-in browser session's sign-in row forward, at most once
// a minute, so the account security page can show when each device was last active.
type TouchSignInSession struct{}

func (TouchSignInSession) Handle(r *web.Request, next web.Next) *web.Response {
	if !r.HasSession() {
		return next(r)
	}
	id, ok := r.Session().Value[int64](signInEventKey)
	if !ok {
		return next(r)
	}
	now := date.Now(r)
	if touched, _ := r.Session().Value[int64](signInTouchedKey); now.Unix()-touched >= touchEverySeconds {
		r.Session().Put(signInTouchedKey, now.Unix())
		if _, err := db.Exec(r, "update sign_in_events set last_active_at = ? where id = ? and signed_out_at is null", now, id); err != nil {
			return web.Fail(err)
		}
	}
	return next(r)
}

// RememberSignInEvent ties this browser session to its sign-in row.
func RememberSignInEvent(r *web.Request, id int64) {
	r.Session().Put(signInEventKey, id)
	r.Session().Put(signInTouchedKey, date.Now(r).Unix())
}

// CurrentSignInEventID returns this browser session's sign-in row, or 0 when it has none.
func CurrentSignInEventID(r *web.Request) int64 {
	id, _ := r.Session().Value[int64](signInEventKey)
	return id
}

// RecordSignOut marks this browser session's sign-in row as signed out.
func RecordSignOut(r *web.Request) error {
	id, ok := r.Session().Pull[int64](signInEventKey)
	if !ok {
		return nil
	}
	now := date.Now(r)
	_, err := db.Exec(r, "update sign_in_events set signed_out_at = ?, last_active_at = ? where id = ? and signed_out_at is null", now, now, id)
	return err
}
