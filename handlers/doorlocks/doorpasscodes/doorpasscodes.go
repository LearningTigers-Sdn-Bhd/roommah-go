package doorpasscodes

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/doorlocks"
	"app/guards"
	"app/integrations/ttlock"
	"app/models"
)

type StorePasscode struct {
	LockID     int64  `json:"lock_id"`
	Kind       string `json:"kind"`
	CustomCode string `json:"custom_code"`
	Label      string `json:"label"`
	Hours      int    `json:"hours"`
}

func (f *StorePasscode) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.LockID, rule.Required, rule.Min(1)),
		rule.Field(&f.Kind, rule.Required, rule.In("generated", "custom")),
		rule.Field(&f.Label, rule.Required, rule.Max(120)),
	)
}

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	form, err := r.Validate[StorePasscode]()
	if err != nil {
		return web.Fail(err)
	}
	hours := form.Hours
	if hours <= 0 || hours > 720 {
		hours = 24
	}
	now := date.Now(r)
	starts := now.Truncate(time.Hour)
	ends := starts.Add(time.Duration(hours) * time.Hour)
	key := fmt.Sprintf("manual:%d:%d:%d", prop.ID, form.LockID, now.UnixNano())

	_, err = doorlocks.IssueDoorPasscode(r, prop, models.CurrentUser(r), doorlocks.IssuePasscodeInput{
		LockID:         form.LockID,
		Kind:           models.PasscodeKind(form.Kind),
		CustomCode:     form.CustomCode,
		PasscodeLength: 6,
		Label:          form.Label,
		StartsAt:       starts,
		EndsAt:         ends,
		IdempotencyKey: key,
	})
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, ttlock.ErrNotConfigured) ||
			errors.Is(err, doorlocks.ErrDoorLockGatewayNeeded) ||
			errors.Is(err, doorlocks.ErrPasscodeWeak) ||
			errors.Is(err, doorlocks.ErrPasscodeLengthInvalid) ||
			errors.Is(err, doorlocks.ErrDoorLockNotConnected) ||
			errors.Is(err, doorlocks.ErrNotTTLock) {
			return web.Invalid("custom_code", err.Error())
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Door passcode issued.")
	return web.Redirect(fmt.Sprintf("/p/%s/settings/door-locks", prop.Code))
}
