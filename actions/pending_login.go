package actions

import (
	"go.laravel.com/date"
	"go.laravel.com/web"
)

const (
	pendingLoginAtKey   = "login.pending.at"
	PendingLoginMinutes = NewDeviceCodeValidMinutes
)

// MarkPendingLogin starts the clock on a sign-in that passed the password and still owes a second step.
func MarkPendingLogin(r *web.Request) {
	r.Session().Put(pendingLoginAtKey, date.Now(r).Unix())
}

// PendingLoginExpired reports whether the second step is too late, so a forgotten tab cannot finish a sign-in hours later.
func PendingLoginExpired(r *web.Request) bool {
	at, ok := r.Session().Value[int64](pendingLoginAtKey)
	return !ok || date.Now(r).Unix()-at > PendingLoginMinutes*60
}
