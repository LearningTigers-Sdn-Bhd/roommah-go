package doorlocks

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
	"app/services"
)

var (
	ErrPasscodeWeak          = errors.New("choose a stronger PIN (avoid repeated digits like 1111 or sequences like 1234)")
	ErrPasscodeLengthInvalid = errors.New("PIN must be 4 to 9 digits")
	ErrPasscodeNotReady      = errors.New("passcode has no decrypted code")
)

type IssuePasscodeInput struct {
	LockID         int64
	StayID         *int64
	Kind           models.PasscodeKind
	CustomCode     string
	PasscodeLength int
	Label          string
	StartsAt       time.Time
	EndsAt         time.Time
	IdempotencyKey string
}

func ComputeStayPasscodeWindow(ctx context.Context, prop *models.Property, stay models.Stay, kind models.PasscodeKind) (time.Time, time.Time, *time.Location) {
	tz := "Asia/Kuala_Lumpur"
	checkInStr := "15:00"
	checkOutStr := "11:00"
	if setting, err := model.Query[models.PropertySetting]().WhereEq("property_id", prop.ID).First(ctx); err == nil {
		if setting.TimeZone != "" {
			tz = setting.TimeZone
		}
		if len(setting.CheckInTime) == 5 {
			checkInStr = setting.CheckInTime
		}
		if len(setting.CheckOutTime) == 5 {
			checkOutStr = setting.CheckOutTime
		}
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.UTC
	}

	inH, inM := parseHourMinute(checkInStr, 15, 0)
	outH, outM := parseHourMinute(checkOutStr, 11, 0)
	if stay.IsDayUse() {
		inH, inM = *stay.DayUseStart/60, *stay.DayUseStart%60
		outH, outM = *stay.DayUseEnd/60, *stay.DayUseEnd%60
	}

	starts := time.Date(stay.ArrivalDate.Year, time.Month(stay.ArrivalDate.Month), stay.ArrivalDate.Day, inH, inM, 0, 0, loc)
	ends := time.Date(stay.DepartureDate.Year, time.Month(stay.DepartureDate.Month), stay.DepartureDate.Day, outH, outM, 0, 0, loc)

	if kind == models.PasscodeKindGenerated && !stay.IsDayUse() {
		starts = starts.Truncate(time.Hour)
		if ends.Minute() > 0 || ends.Second() > 0 {
			ends = ends.Truncate(time.Hour).Add(time.Hour)
		}
	}
	return starts.UTC(), ends.UTC(), loc
}

func IssueDoorPasscode(ctx context.Context, prop *models.Property, actor *models.User, input IssuePasscodeInput) (models.DoorPasscode, error) {
	lock, err := model.Query[models.DoorLock]().WhereEq("id", input.LockID).WhereEq("property_id", prop.ID).First(ctx)
	if err != nil {
		return models.DoorPasscode{}, err
	}
	if !lock.IsTTLock() || lock.TTLockLockID == nil {
		return models.DoorPasscode{}, ErrNotTTLock
	}
	if input.Kind == models.PasscodeKindCustom && !lock.HasGateway {
		return models.DoorPasscode{}, ErrDoorLockGatewayNeeded
	}
	if input.CustomCode != "" {
		if err := validateCustomPIN(input.CustomCode); err != nil {
			return models.DoorPasscode{}, err
		}
	}

	conn, err := model.Query[models.DoorLockConnection]().WhereEq("property_id", prop.ID).First(ctx)
	if db.IsNotFound(err) {
		return models.DoorPasscode{}, ErrDoorLockNotConnected
	}
	if err != nil {
		return models.DoorPasscode{}, err
	}

	existing, err := model.Query[models.DoorPasscode]().WhereEq("idempotency_key", input.IdempotencyKey).First(ctx)
	if err == nil && existing.Status == models.PasscodeActive {
		return existing, nil
	}

	row, err := preparePasscodeRow(ctx, prop.ID, actor, lock.ID, input, existing, err == nil)
	if err != nil {
		return models.DoorPasscode{}, err
	}

	return executeTTLockPasscodeIssue(ctx, prop, actor, &conn, lock, row, input)
}

func RevokeDoorPasscode(ctx context.Context, prop *models.Property, actor *models.User, passcodeID int64) (models.DoorPasscode, error) {
	row, err := model.Query[models.DoorPasscode]().WhereEq("id", passcodeID).WhereEq("property_id", prop.ID).First(ctx)
	if err != nil {
		return models.DoorPasscode{}, err
	}
	if row.Status == models.PasscodeRevoked || row.Status == models.PasscodeExpired {
		return row, nil
	}
	lock, err := model.Find[models.DoorLock](ctx, row.DoorLockID)
	if err != nil {
		return models.DoorPasscode{}, err
	}
	conn, err := model.Query[models.DoorLockConnection]().WhereEq("property_id", prop.ID).First(ctx)
	if err != nil {
		return models.DoorPasscode{}, err
	}
	token, err := EnsureValidTTLockToken(ctx, &conn)
	if err != nil {
		return models.DoorPasscode{}, err
	}

	if lock.TTLockLockID == nil {
		return models.DoorPasscode{}, ErrNotTTLock
	}
	if lock.HasGateway && row.TTLockPasscodeID != nil {
		if err := services.From(ctx).TTLock.DeletePasscode(ctx, token, *lock.TTLockLockID, *row.TTLockPasscodeID); err != nil {
			return models.DoorPasscode{}, err
		}
	} else {
		if delCode, delErr := services.From(ctx).TTLock.GetDeletePasscode(ctx, token, *lock.TTLockLockID); delErr == nil && delCode != "" {
			note := fmt.Sprintf("No gateway on lock. Type Delete PIN %s on the keypad to clear used passcodes.", delCode)
			if enc, encErr := crypt.EncryptString(ctx, note); encErr == nil {
				row.RevokeNoteEncrypted = &enc
			}
		}
	}

	now := date.Now(ctx)
	row.Status = models.PasscodeRevoked
	row.RevokedAt = &now
	if err := model.Save(ctx, &row); err != nil {
		return models.DoorPasscode{}, err
	}
	_ = core.LogActivity(ctx, new(prop.ID), actor, "door_passcode.revoked", "door_passcode", row.ID, map[string]any{
		"lock_id": row.DoorLockID, "stay_id": row.StayID,
	})
	return row, nil
}

func RetryDoorPasscode(ctx context.Context, prop *models.Property, actor *models.User, passcodeID int64) (models.DoorPasscode, error) {
	row, err := model.Query[models.DoorPasscode]().WhereEq("id", passcodeID).WhereEq("property_id", prop.ID).First(ctx)
	if err != nil {
		return models.DoorPasscode{}, err
	}
	return IssueDoorPasscode(ctx, prop, actor, IssuePasscodeInput{
		LockID:         row.DoorLockID,
		StayID:         row.StayID,
		Kind:           row.Kind,
		Label:          row.Label,
		StartsAt:       row.StartsAt,
		EndsAt:         row.EndsAt,
		IdempotencyKey: row.IdempotencyKey,
	})
}

func RevealDoorPasscode(ctx context.Context, prop *models.Property, actor *models.User, stayID *int64, passcodeID int64) (string, error) {
	q := model.Query[models.DoorPasscode]().WhereEq("id", passcodeID).WhereEq("property_id", prop.ID)
	if stayID != nil {
		q = q.WhereEq("stay_id", *stayID)
	}
	row, err := q.First(ctx)
	if err != nil {
		return "", err
	}
	if row.CodeEncrypted == nil || *row.CodeEncrypted == "" {
		return "", ErrPasscodeNotReady
	}
	plain, err := crypt.DecryptString(ctx, *row.CodeEncrypted)
	if err != nil {
		return "", err
	}
	// Audit every staff view without ever logging the passcode value.
	if err := core.LogActivity(ctx, new(prop.ID), actor, "door_passcode.viewed", "door_passcode", row.ID, map[string]any{
		"stay_id": row.StayID, "lock_id": row.DoorLockID,
	}); err != nil {
		return "", err
	}
	return plain, nil
}

func preparePasscodeRow(
	ctx context.Context,
	propID int64,
	actor *models.User,
	lockID int64,
	input IssuePasscodeInput,
	existing models.DoorPasscode,
	found bool,
) (models.DoorPasscode, error) {
	if found {
		existing.Status = models.PasscodePending
		existing.Error = nil
		existing.RevokeNoteEncrypted = nil
		existing.StartsAt = input.StartsAt
		existing.EndsAt = input.EndsAt
		return existing, model.Save(ctx, &existing)
	}
	var issuedBy *int64
	if actor != nil {
		issuedBy = new(actor.ID)
	}
	row := models.DoorPasscode{
		PropertyID: propID, DoorLockID: lockID, StayID: input.StayID,
		Kind: input.Kind, Status: models.PasscodePending, Label: input.Label,
		StartsAt: input.StartsAt, EndsAt: input.EndsAt,
		IssuedBy: issuedBy, IdempotencyKey: input.IdempotencyKey,
	}
	return row, model.Create(ctx, &row)
}

func executeTTLockPasscodeIssue(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	conn *models.DoorLockConnection,
	lock models.DoorLock,
	row models.DoorPasscode,
	input IssuePasscodeInput,
) (models.DoorPasscode, error) {
	token, err := EnsureValidTTLockToken(ctx, conn)
	if err != nil {
		return recordPasscodeFailure(ctx, prop, row, lock.Name, err)
	}

	var plainCode string
	var ttlockPwdID int64

	if input.Kind == models.PasscodeKindCustom {
		plainCode = input.CustomCode
		if plainCode == "" {
			plainCode = generateRandomStrongPIN(max(4, min(9, input.PasscodeLength)))
		}
		ttlockPwdID, err = services.From(ctx).TTLock.AddCustomPasscode(
			ctx, token, *lock.TTLockLockID, plainCode, input.Label,
			input.StartsAt.UnixMilli(), input.EndsAt.UnixMilli(),
		)
	} else {
		resp, gErr := services.From(ctx).TTLock.GetGeneratedPasscode(
			ctx, token, *lock.TTLockLockID, input.Label,
			input.StartsAt.UnixMilli(), input.EndsAt.UnixMilli(),
		)
		err = gErr
		plainCode, ttlockPwdID = resp.KeyboardPwd, resp.KeyboardPwdID
	}
	if err != nil {
		return recordPasscodeFailure(ctx, prop, row, lock.Name, err)
	}

	enc, err := crypt.EncryptString(ctx, plainCode)
	if err != nil {
		return models.DoorPasscode{}, err
	}
	row.Status = models.PasscodeActive
	row.CodeEncrypted = &enc
	row.TTLockPasscodeID = new(ttlockPwdID)
	row.Error = nil
	if err := model.Save(ctx, &row); err != nil {
		return models.DoorPasscode{}, err
	}
	// Never log plainCode.
	_ = core.LogActivity(ctx, new(prop.ID), actor, "door_passcode.issued", "door_passcode", row.ID, map[string]any{
		"lock_id": lock.ID, "stay_id": row.StayID, "kind": row.Kind,
	})
	return row, nil
}

func recordPasscodeFailure(ctx context.Context, prop *models.Property, row models.DoorPasscode, lockName string, cause error) (models.DoorPasscode, error) {
	msg := cause.Error()
	row.Status = models.PasscodeFailed
	row.Error = &msg
	_ = model.Save(ctx, &row)
	_ = NotifyDoorLockFailed(ctx, prop, row.StayID, lockName, msg)
	return row, cause
}

func validateCustomPIN(code string) error {
	if len(code) < 4 || len(code) > 9 {
		return ErrPasscodeLengthInvalid
	}
	for _, r := range code {
		if r < '0' || r > '9' {
			return ErrPasscodeLengthInvalid
		}
	}
	if isWeakPIN(code) {
		return ErrPasscodeWeak
	}
	return nil
}

func isWeakPIN(code string) bool {
	allSame, asc, desc := true, true, true
	for i := 1; i < len(code); i++ {
		if code[i] != code[0] {
			allSame = false
		}
		if code[i] != code[i-1]+1 {
			asc = false
		}
		if code[i] != code[i-1]-1 {
			desc = false
		}
	}
	return allSame || asc || desc
}

func generateRandomStrongPIN(length int) string {
	if length < 4 || length > 9 {
		length = 6
	}
	ten := big.NewInt(10)
	for range 20 {
		var b strings.Builder
		for range length {
			n, _ := rand.Int(rand.Reader, ten)
			b.WriteByte(byte('0' + n.Int64()))
		}
		pin := b.String()
		if !isWeakPIN(pin) {
			return pin
		}
	}
	return "482916"[:length]
}

func parseHourMinute(hhmm string, defH, defM int) (int, int) {
	parts := strings.Split(hhmm, ":")
	if len(parts) != 2 {
		return defH, defM
	}
	h, err1 := strconv.Atoi(parts[0])
	m, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return defH, defM
	}
	return h, m
}
