package doorlocks

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
	"app/notifications"
	"app/services"
)

type GuestDoorCodeView struct {
	Status  string `json:"status"` // "active", "pending", "failed", "none"
	Code    string `json:"code,omitempty"`
	Window  string `json:"window,omitempty"`
	Message string `json:"message,omitempty"`
}

func SyncStayPasscodes(ctx context.Context, propertyID, stayID int64) error {
	prop, err := model.Find[models.Property](ctx, propertyID)
	if err != nil || prop.Status != models.PropertyLive {
		return nil
	}
	active, err := AllowsProvider(ctx, &prop, models.LockProviderTTLock)
	if err != nil || !active {
		return nil
	}
	conn, err := model.Query[models.DoorLockConnection]().WhereEq("property_id", prop.ID).First(ctx)
	if db.IsNotFound(err) || !conn.Enabled {
		return nil
	}
	if err != nil {
		return err
	}
	stay, err := model.Query[models.Stay]().WhereEq("id", stayID).WhereEq("property_id", prop.ID).With("guest").First(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	shouldHaveCode := stay.Status == models.StayCheckedIn ||
		(stay.Status == models.StayConfirmed && conn.IssueTiming == models.PasscodeTimingPreArrival)

	if !shouldHaveCode || stay.UnitID == nil {
		return revokeAllStayPasscodes(ctx, &prop, stay.ID, 0)
	}

	lock, err := model.Query[models.DoorLock]().
		WhereEq("property_id", prop.ID).WhereEq("unit_id", *stay.UnitID).WhereEq("provider", models.LockProviderTTLock).First(ctx)
	if db.IsNotFound(err) {
		return revokeAllStayPasscodes(ctx, &prop, stay.ID, 0)
	}
	if err != nil {
		return err
	}

	// Revoke any live passcode on an old unit's lock (handles unit moves).
	if err := revokeAllStayPasscodes(ctx, &prop, stay.ID, lock.ID); err != nil {
		return err
	}

	kind := models.PasscodeKindGenerated
	if conn.PasscodeMode == models.PasscodeModeCustom && lock.HasGateway {
		kind = models.PasscodeKindCustom
	}
	startsAt, endsAt, _ := ComputeStayPasscodeWindow(ctx, &prop, stay, kind)
	if !prop.BusinessDate.IsZero() {
		if stay.DepartureDate.Before(prop.BusinessDate) {
			return nil
		}
	} else if !endsAt.After(date.Now(ctx)) {
		return nil
	}

	return ensurePasscodeOnLock(ctx, &prop, &conn, stay, lock, kind, startsAt, endsAt)
}

func ensurePasscodeOnLock(
	ctx context.Context,
	prop *models.Property,
	conn *models.DoorLockConnection,
	stay models.Stay,
	lock models.DoorLock,
	kind models.PasscodeKind,
	startsAt, endsAt time.Time,
) error {
	existing, err := model.Query[models.DoorPasscode]().
		WhereEq("property_id", prop.ID).WhereEq("stay_id", stay.ID).
		WhereEq("door_lock_id", lock.ID).WhereEq("status", models.PasscodeActive).
		OrderByDesc("id").First(ctx)
	if err == nil {
		if existing.StartsAt.Equal(startsAt) && existing.EndsAt.Equal(endsAt) {
			return nil
		}
		if existing.Kind == models.PasscodeKindCustom && lock.HasGateway && lock.TTLockLockID != nil && existing.TTLockPasscodeID != nil && existing.CodeEncrypted != nil {
			if plain, decErr := crypt.DecryptString(ctx, *existing.CodeEncrypted); decErr == nil {
				if token, tErr := EnsureValidTTLockToken(ctx, conn); tErr == nil {
					if err := services.From(ctx).TTLock.ChangePasscodeWindow(
						ctx, token, *lock.TTLockLockID, *existing.TTLockPasscodeID, plain,
						startsAt.UnixMilli(), endsAt.UnixMilli(),
					); err == nil {
						existing.StartsAt, existing.EndsAt = startsAt, endsAt
						return model.Save(ctx, &existing)
					}
				}
			}
		}
		if _, err := RevokeDoorPasscode(ctx, prop, nil, existing.ID); err != nil {
			return err
		}
	}

	label := stayLockLabel(stay)
	key := fmt.Sprintf("stay:%d:%d:%d", stay.ID, lock.ID, endsAt.Unix())
	_, err = IssueDoorPasscode(ctx, prop, nil, IssuePasscodeInput{
		LockID: lock.ID, StayID: new(stay.ID), Kind: kind,
		PasscodeLength: conn.PasscodeLength, Label: label,
		StartsAt: startsAt, EndsAt: endsAt, IdempotencyKey: key,
	})
	return err
}

func revokeAllStayPasscodes(ctx context.Context, prop *models.Property, stayID, keepLockID int64) error {
	live, err := db.Select[models.DoorPasscode](ctx, `
		select * from door_passcodes
		where property_id = ? and stay_id = ? and status in ('pending', 'active')
	`, prop.ID, stayID)
	if err != nil {
		return err
	}
	for _, p := range live {
		if keepLockID > 0 && p.DoorLockID == keepLockID {
			continue
		}
		if _, err := RevokeDoorPasscode(ctx, prop, nil, p.ID); err != nil {
			return err
		}
	}
	return nil
}

func ExpireDoorPasscodes(ctx context.Context) (int, error) {
	now := date.Now(ctx)
	expired, err := db.Select[models.DoorPasscode](ctx, `
		select * from door_passcodes
		where status = 'active' and ends_at <= ?
		order by id asc
	`, now)
	if err != nil || len(expired) == 0 {
		return 0, err
	}
	count := 0
	for _, row := range expired {
		if row.TTLockPasscodeID != nil {
			if lock, lErr := model.Find[models.DoorLock](ctx, row.DoorLockID); lErr == nil && lock.HasGateway && lock.TTLockLockID != nil {
				if conn, cErr := model.Query[models.DoorLockConnection]().WhereEq("property_id", row.PropertyID).First(ctx); cErr == nil {
					if token, tErr := EnsureValidTTLockToken(ctx, &conn); tErr == nil {
						_ = services.From(ctx).TTLock.DeletePasscode(ctx, token, *lock.TTLockLockID, *row.TTLockPasscodeID)
					}
				}
			}
		}
		row.Status = models.PasscodeExpired
		if err := model.Save(ctx, &row); err == nil {
			count++
		}
	}
	return count, nil
}

func DecryptStayActivePasscode(ctx context.Context, prop *models.Property, stay models.Stay) GuestDoorCodeView {
	if stay.Status != models.StayConfirmed && stay.Status != models.StayCheckedIn {
		return GuestDoorCodeView{Status: "none"}
	}
	activeFlag, err := AllowsProvider(ctx, prop, models.LockProviderTTLock)
	if err != nil || !activeFlag || stay.UnitID == nil {
		return GuestDoorCodeView{Status: "none"}
	}
	lock, err := model.Query[models.DoorLock]().
		WhereEq("property_id", prop.ID).WhereEq("unit_id", *stay.UnitID).WhereEq("provider", models.LockProviderTTLock).First(ctx)
	if err != nil {
		return GuestDoorCodeView{Status: "none"}
	}

	latest, err := model.Query[models.DoorPasscode]().
		WhereEq("property_id", prop.ID).WhereEq("stay_id", stay.ID).
		WhereEq("door_lock_id", lock.ID).OrderByDesc("id").First(ctx)
	if db.IsNotFound(err) {
		if stay.Status == models.StayCheckedIn {
			return GuestDoorCodeView{
				Status:  "pending",
				Message: guestDoorCodeHelpMessage(prop, "Your door code is not ready yet."),
			}
		}
		return GuestDoorCodeView{Status: "none"}
	}
	if err != nil {
		return GuestDoorCodeView{Status: "none"}
	}

	switch latest.Status {
	case models.PasscodeActive:
		if latest.CodeEncrypted == nil {
			return GuestDoorCodeView{Status: "failed", Message: guestDoorCodeHelpMessage(prop, "Your door code is not ready yet.")}
		}
		plain, decErr := crypt.DecryptString(ctx, *latest.CodeEncrypted)
		if decErr != nil {
			return GuestDoorCodeView{Status: "failed", Message: guestDoorCodeHelpMessage(prop, "Your door code is not ready yet.")}
		}
		_, _, loc := ComputeStayPasscodeWindow(ctx, prop, stay, latest.Kind)
		win := fmt.Sprintf("%s to %s", latest.StartsAt.In(loc).Format("2 Jan 15:04"), latest.EndsAt.In(loc).Format("2 Jan 15:04 MST"))
		return GuestDoorCodeView{Status: "active", Code: plain, Window: win}
	case models.PasscodePending:
		return GuestDoorCodeView{Status: "pending", Message: guestDoorCodeHelpMessage(prop, "Your door code is being prepared.")}
	case models.PasscodeFailed:
		return GuestDoorCodeView{Status: "failed", Message: guestDoorCodeHelpMessage(prop, "Your door code is not ready yet.")}
	default:
		return GuestDoorCodeView{Status: "none"}
	}
}

func NotifyDoorLockFailed(ctx context.Context, prop *models.Property, stayID *int64, lockName, reason string) error {
	recipients, err := core.ActiveStaffWithPermission(ctx, prop.ID, models.PermLocksView, nil)
	if err != nil || len(recipients) == 0 {
		return err
	}
	actionURL := fmt.Sprintf("/p/%s/settings/door-locks", prop.Code)
	if stayID != nil {
		actionURL = fmt.Sprintf("/p/%s/stays/%d", prop.Code, *stayID)
	}
	payload := notifications.StaffEventPayload{
		PropertyName: prop.Name,
		Title:        fmt.Sprintf("Door code failed on %s", lockName),
		Body:         fmt.Sprintf("TTLock could not issue a passcode on %s (%s). Retry from the stay or Door locks settings.", lockName, reason),
		ActionLabel:  "Retry door code",
		ActionURL:    actionURL,
	}
	return core.DispatchStaffNotification(ctx, prop.ID, nil, stayID, models.NotifDoorLockFailed, recipients, payload, notifications.DoorLockFailed{
		StayID: stayID, StaffEventPayload: payload,
	})
}

func guestDoorCodeHelpMessage(prop *models.Property, problem string) string {
	var contacts []string
	if prop.ContactPhone != nil && strings.TrimSpace(*prop.ContactPhone) != "" {
		contacts = append(contacts, strings.TrimSpace(*prop.ContactPhone))
	}
	if prop.ContactEmail != nil && strings.TrimSpace(*prop.ContactEmail) != "" {
		contacts = append(contacts, strings.TrimSpace(*prop.ContactEmail))
	}
	if len(contacts) > 0 {
		return fmt.Sprintf("%s Contact your host at %s.", problem, strings.Join(contacts, " or "))
	}
	return problem + " Contact your host."
}

func stayLockLabel(stay models.Stay) string {
	code := stay.Reference
	if stay.ShortCode != nil && *stay.ShortCode != "" {
		code = *stay.ShortCode
	}
	name := "Guest"
	if stay.Guest != nil && strings.TrimSpace(stay.Guest.Name) != "" {
		name = strings.TrimSpace(stay.Guest.Name)
	}
	label := fmt.Sprintf("%s - %s", code, name)
	if len(label) > 60 {
		return label[:60]
	}
	return label
}
