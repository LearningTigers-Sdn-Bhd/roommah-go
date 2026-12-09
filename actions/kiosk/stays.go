package kiosk

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

const KeyWindowDuration = 30 * time.Minute

type WindowState string

const (
	WindowOpen    WindowState = "open"
	WindowEarly   WindowState = "early"
	WindowEnded   WindowState = "ended"
	WindowNotLive WindowState = "not_live"
)

var (
	ErrBookingNotFound = errors.New("We could not find that booking. Check your reference or ask our team for help.")
	ErrHoldExpired     = errors.New("This room hold has expired. Start a new walk-in booking.")
	ErrNotOpen         = errors.New("Check-in is not open yet. Ask our team for help.")
)

type Money struct {
	AmountMinor int64  `json:"amount_minor"`
	Currency    string `json:"currency"`
}

func MoneyMinor(amount numeric.Decimal, currency string) Money {
	return Money{AmountMinor: core.DecimalToCents(amount), Currency: currency}
}

type StayLookupOptions struct {
	Statuses     []models.StayStatus
	Early        bool
	CheckOut     bool
	OwnKioskOnly bool
}

func FindStayByID(ctx context.Context, prop *models.Property, kiosk *models.Kiosk, stayID int64, opts StayLookupOptions) (models.Stay, error) {
	if len(opts.Statuses) == 0 {
		opts.Statuses = []models.StayStatus{models.StayConfirmed}
	}
	stay, err := model.Query[models.Stay]().WhereEq("property_id", prop.ID).WhereEq("id", stayID).First(ctx)
	if db.IsNotFound(err) {
		return models.Stay{}, ErrBookingNotFound
	}
	if err != nil {
		return models.Stay{}, err
	}
	if !opts.CheckOut {
		if expired, expErr := IsWalkInHoldExpired(ctx, prop.ID, stay); expErr != nil {
			return models.Stay{}, expErr
		} else if expired {
			return models.Stay{}, ErrHoldExpired
		}
	}
	if !slices.Contains(opts.Statuses, stay.Status) {
		return models.Stay{}, ErrBookingNotFound
	}
	if opts.OwnKioskOnly && stay.Status == models.StayCheckedIn && !HasOwnKioskKeyAccess(stay, kiosk.ID, date.Now(ctx)) {
		return models.Stay{}, ErrBookingNotFound
	}
	if opts.CheckOut {
		ok, err := CheckOutWindowOpen(ctx, prop, stay)
		if err != nil || !ok {
			return models.Stay{}, ErrBookingNotFound
		}
		return stay, nil
	}
	if stay.Status == models.StayCheckedIn {
		return stay, nil
	}
	win, err := StayWindow(ctx, prop, stay)
	if err != nil {
		return models.Stay{}, err
	}
	if win == WindowOpen || (opts.Early && win == WindowEarly) {
		return stay, nil
	}
	return models.Stay{}, ErrBookingNotFound
}

func HasOwnKioskKeyAccess(stay models.Stay, kioskID int64, now time.Time) bool {
	if stay.Status != models.StayCheckedIn || stay.KioskCheckedInByID == nil || *stay.KioskCheckedInByID != kioskID || stay.KioskCheckedInAt == nil {
		return false
	}
	elapsed := now.Sub(*stay.KioskCheckedInAt)
	return elapsed >= 0 && elapsed <= KeyWindowDuration
}

func StayWindow(ctx context.Context, prop *models.Property, stay models.Stay) (WindowState, error) {
	biz, ok, err := OpenBusinessDate(ctx, prop.ID)
	if err != nil {
		return WindowNotLive, err
	}
	if !ok {
		return WindowNotLive, nil
	}
	day := checkInStayDay(ctx, prop.ID, stay, biz)
	if stay.IsDayUse() {
		if day.After(stay.ArrivalDate) {
			return WindowEnded, nil
		}
	} else if !day.Before(stay.DepartureDate) {
		return WindowEnded, nil
	}
	if day.Before(stay.ArrivalDate) {
		return WindowEarly, nil
	}
	return WindowOpen, nil
}

func CheckOutWindowOpen(ctx context.Context, prop *models.Property, stay models.Stay) (bool, error) {
	biz, ok, err := OpenBusinessDate(ctx, prop.ID)
	if err != nil || !ok {
		return false, err
	}
	day := checkOutStayDay(ctx, prop.ID, stay, biz)
	return !day.Before(stay.DepartureDate), nil
}

func OpenBusinessDate(ctx context.Context, propertyID int64) (date.Date, bool, error) {
	bd, err := model.Query[models.BusinessDate]().
		WhereEq("property_id", propertyID).WhereEq("status", models.BusinessDateOpen).
		OrderByDesc("date").First(ctx)
	if db.IsNotFound(err) {
		return date.Date{}, false, nil
	}
	if err != nil {
		return date.Date{}, false, err
	}
	return bd.Date, true, nil
}

func CheckInOpensAt(ctx context.Context, prop *models.Property, stay models.Stay) time.Time {
	loc, checkInStr := propertyLocationAndCheckIn(ctx, prop.ID)
	h, m := parseClock(checkInStr, 15, 0)
	if stay.IsDayUse() && stay.DayUseStart != nil {
		h, m = *stay.DayUseStart/60, *stay.DayUseStart%60
	}
	return time.Date(stay.ArrivalDate.Year, time.Month(stay.ArrivalDate.Month), stay.ArrivalDate.Day, h, m, 0, 0, loc)
}

func CheckInTimeReached(ctx context.Context, prop *models.Property, stay models.Stay) bool {
	return !date.Now(ctx).Before(CheckInOpensAt(ctx, prop, stay))
}

func StayGuest(ctx context.Context, propertyID int64, stay models.Stay) (*models.Guest, error) {
	guest, err := db.SelectOne[models.Guest](ctx, `
		select g.* from guests g
		where g.property_id = ? and g.id = coalesce(
			(select sg.guest_id from stay_guests sg where sg.stay_id = ? and sg.is_primary order by sg.id asc limit 1),
			?
		)
	`, propertyID, stay.ID, stay.GuestID)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if guest.MergedIntoID != nil || guest.AnonymizedAt != nil {
		return nil, nil
	}
	return &guest, nil
}

func StayRoomNumber(ctx context.Context, propertyID int64, stay models.Stay) (*string, error) {
	if stay.UnitID != nil {
		name, err := db.SelectOne[string](ctx, "select name from units where property_id = ? and id = ?", propertyID, *stay.UnitID)
		if err == nil {
			return &name, nil
		}
		if !db.IsNotFound(err) {
			return nil, err
		}
	}
	if stay.BedID != nil {
		name, err := db.SelectOne[string](ctx, `
			select u.name from beds b join units u on u.id = b.unit_id and u.property_id = b.property_id
			where b.property_id = ? and b.id = ?
		`, propertyID, *stay.BedID)
		if err == nil {
			return &name, nil
		}
		if !db.IsNotFound(err) {
			return nil, err
		}
	}
	return nil, nil
}

func checkInStayDay(ctx context.Context, propertyID int64, stay models.Stay, biz date.Date) date.Date {
	loc, _ := propertyLocationAndCheckIn(ctx, propertyID)
	cal := date.Of(date.Now(ctx).In(loc))
	if cal.After(biz) && stay.ArrivalDate == cal {
		return cal
	}
	return biz
}

func checkOutStayDay(ctx context.Context, propertyID int64, stay models.Stay, biz date.Date) date.Date {
	if stay.IsDayUse() {
		return biz
	}
	loc, _ := propertyLocationAndCheckIn(ctx, propertyID)
	cal := date.Of(date.Now(ctx).In(loc))
	if cal.After(biz) {
		return cal
	}
	return biz
}

func propertyLocationAndCheckIn(ctx context.Context, propertyID int64) (*time.Location, string) {
	tz, checkIn := "Asia/Kuala_Lumpur", "15:00"
	if setting, err := core.EnsurePropertySettings(ctx, propertyID); err == nil {
		if strings.TrimSpace(setting.TimeZone) != "" {
			tz = strings.TrimSpace(setting.TimeZone)
		}
		if len(strings.TrimSpace(setting.CheckInTime)) == 5 {
			checkIn = strings.TrimSpace(setting.CheckInTime)
		}
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.UTC
	}
	return loc, checkIn
}

func parseClock(hhmm string, defH, defM int) (int, int) {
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
