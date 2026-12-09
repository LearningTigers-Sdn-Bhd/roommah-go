package doorlocks

import (
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/doorlocks"
	"app/guards"
	"app/models"
	"app/services"
)

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	conn, connErr := model.Query[models.DoorLockConnection]().WhereEq("property_id", prop.ID).First(r)
	if connErr != nil && !db.IsNotFound(connErr) {
		return web.Fail(connErr)
	}
	var connProp any
	if connErr == nil {
		connProp = map[string]any{
			"username":       conn.TTLockUsername,
			"enabled":        conn.Enabled,
			"passcodeMode":   conn.PasscodeMode,
			"passcodeLength": conn.PasscodeLength,
			"issueTiming":    conn.IssueTiming,
			"lastTestedAt":   conn.LastTestedAt,
			"lastError":      conn.LastError,
		}
	}

	locks, err := model.Query[models.DoorLock]().
		WhereEq("property_id", prop.ID).WhereEq("provider", models.LockProviderTTLock).With("unit").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	units, err := model.Query[models.Unit]().WhereEq("property_id", prop.ID).WhereNull("archived_at").OrderBy("position").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	passcodes, err := model.Query[models.DoorPasscode]().
		WhereEq("property_id", prop.ID).With("door_lock", "stay").OrderByDesc("id").Limit(30).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	providers, err := doorlocks.AllowedProviders(r, prop)
	if err != nil {
		return web.Fail(err)
	}

	base := fmt.Sprintf("/p/%s/settings/door-locks", prop.Code)
	var keyportProp any
	if elockOn, kErr := doorlocks.AllowsProvider(r, prop, models.LockProviderELock); kErr != nil {
		return web.Fail(kErr)
	} else if elockOn {
		keyportProp, err = buildKeyportProp(r, prop, base)
		if err != nil {
			return web.Fail(err)
		}
	}
	return inertia.Render("Settings/DoorLocks", inertia.Props{
		"providers":        providers,
		"keyport":          keyportProp,
		"ttlockConfigured": services.From(r).TTLockConfigured(),
		"canManage":        guards.HasPermission(r, models.PermLocksManage),
		"connection":       connProp,
		"locks":            formatLockRows(base, locks),
		"units":            formatUnitOpts(units),
		"passcodes":        formatPasscodeRows(base, prop.Code, passcodes),
		"modeOptions":      models.PasscodeModeOptions(),
		"timingOptions":    models.PasscodeTimingOptions(),
		"connectionUrl":    base + "/connection",
		"syncUrl":          base + "/sync",
		"issueUrl":         base + "/passcodes",
	}).WithHeader("Cache-Control", "no-store")
}

func formatLockRows(base string, locks []models.DoorLock) []map[string]any {
	out := make([]map[string]any, len(locks))
	for i, l := range locks {
		unitName := ""
		if l.Unit != nil {
			unitName = l.Unit.Name
		}
		out[i] = map[string]any{
			"id":             l.ID,
			"name":           l.Name,
			"ttlockLockId":   l.TTLockLockID,
			"unitId":         l.UnitID,
			"unitName":       unitName,
			"batteryPercent": l.BatteryPercent,
			"hasGateway":     l.HasGateway,
			"syncedAt":       l.SyncedAt,
			"linkUrl":        fmt.Sprintf("%s/locks/%d/unit", base, l.ID),
			"unlockUrl":      fmt.Sprintf("%s/locks/%d/unlock", base, l.ID),
		}
	}
	return out
}

func formatUnitOpts(units []models.Unit) []map[string]any {
	out := make([]map[string]any, len(units))
	for i, u := range units {
		out[i] = map[string]any{"value": fmt.Sprint(u.ID), "label": u.Name}
	}
	return out
}

func formatPasscodeRows(base, propCode string, rows []models.DoorPasscode) []map[string]any {
	out := make([]map[string]any, len(rows))
	for i, p := range rows {
		lockName, stayRef, revealURL := "", "", ""
		if p.DoorLock != nil {
			lockName = p.DoorLock.Name
		}
		if p.Stay != nil {
			stayRef = p.Stay.Reference
			revealURL = fmt.Sprintf("/p/%s/stays/%d/passcodes/%d/reveal", propCode, p.Stay.ID, p.ID)
		}
		out[i] = map[string]any{
			"id":        p.ID,
			"label":     p.Label,
			"lockName":  lockName,
			"stayRef":   stayRef,
			"kind":      p.Kind,
			"status":    p.Status.Badge(),
			"startsAt":  p.StartsAt,
			"endsAt":    p.EndsAt,
			"error":     p.Error,
			"hasCode":   p.CodeEncrypted != nil,
			"revokeUrl": fmt.Sprintf("%s/passcodes/%d/revoke", base, p.ID),
			"retryUrl":  fmt.Sprintf("%s/passcodes/%d/retry", base, p.ID),
			"revealUrl": revealURL,
		}
	}
	return out
}
