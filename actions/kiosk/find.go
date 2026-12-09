package kiosk

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/urls"

	"app/actions/ledger"
	"app/models"
)

var ErrAmbiguousReference = errors.New("Multiple stays match this reference. Scan your per-stay pre-check-in QR code or ask our team for help.")

type StepsRequired struct {
	ID               bool `json:"id"`
	RegistrationCard bool `json:"registration_card"`
}

type BookingView struct {
	StayID         int64         `json:"stay_id"`
	BookingRef     string        `json:"booking_ref"`
	GuestName      string        `json:"guest_name"`
	Arrival        string        `json:"arrival"`
	Departure      string        `json:"departure"`
	UnitType       string        `json:"unit_type"`
	StepsRequired  StepsRequired `json:"steps_required"`
	Status         string        `json:"status"`
	CheckInOpen    bool          `json:"check_in_open"`
	CheckInOpensAt *string       `json:"check_in_opens_at"`
	CheckOutOpen   bool          `json:"check_out_open"`
	KeyAvailable   bool          `json:"key_available"`
	RoomNumber     *string       `json:"room_number"`
}

func FindByReference(ctx context.Context, prop *models.Property, kiosk *models.Kiosk, rawRef string) (BookingView, error) {
	ref := strings.ToLower(strings.TrimSpace(rawRef))
	if ref == "" {
		return BookingView{}, ErrBookingNotFound
	}
	stays, err := db.Select[models.Stay](ctx, `
		select s.* from stays s
		where s.property_id = ? and s.status in ('confirmed', 'checked_in')
		  and (lower(s.reference) = ? or exists(
		      select 1 from stay_groups g where g.id = s.stay_group_id and g.property_id = s.property_id and lower(g.reference) = ?
		  ))
		order by s.arrival_date asc, s.id asc limit 2
	`, prop.ID, ref, ref)
	if err != nil {
		return BookingView{}, err
	}
	if len(stays) == 0 {
		if expired, expErr := IsExpiredWalkInReference(ctx, prop.ID, ref); expErr != nil {
			return BookingView{}, expErr
		} else if expired {
			return BookingView{}, ErrHoldExpired
		}
		return BookingView{}, ErrBookingNotFound
	}
	if len(stays) > 1 {
		return BookingView{}, ErrAmbiguousReference
	}
	return buildFoundBooking(ctx, prop, kiosk, stays[0])
}

func FindByQRToken(ctx context.Context, prop *models.Property, kiosk *models.Kiosk, raw string) (BookingView, error) {
	stayID, ok := parseSignedStayQR(ctx, prop.Code, raw)
	if !ok {
		return BookingView{}, ErrBookingNotFound
	}
	stay, err := model.Query[models.Stay]().
		WhereEq("property_id", prop.ID).WhereEq("id", stayID).
		WhereIn("status", []models.StayStatus{models.StayConfirmed, models.StayCheckedIn}).
		First(ctx)
	if db.IsNotFound(err) {
		return BookingView{}, ErrBookingNotFound
	}
	if err != nil {
		return BookingView{}, err
	}
	return buildFoundBooking(ctx, prop, kiosk, stay)
}

func parseSignedStayQR(ctx context.Context, propCode, raw string) (int64, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, false
	}
	parsed, err := url.Parse(urls.To(ctx, raw))
	if err != nil || parsed.Query().Get("expires") == "" || parsed.Query().Get("signature") == "" {
		return 0, false
	}
	if !verifySignedStayURL(ctx, parsed) {
		return 0, false
	}
	parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	// Matches /guest/{code}/stays/{stay} or /guest/{code}/stays/{stay}/pre-check-in.
	if (len(parts) != 4 && (len(parts) != 5 || parts[4] != "pre-check-in")) || parts[0] != "guest" || parts[2] != "stays" {
		return 0, false
	}
	if !strings.EqualFold(parts[1], propCode) {
		return 0, false
	}
	stayID, err := strconv.ParseInt(parts[3], 10, 64)
	return stayID, err == nil && stayID > 0
}

func verifySignedStayURL(ctx context.Context, parsed *url.URL) bool {
	if urls.Verify(ctx, parsed) == nil {
		return true
	}
	cfg := config.From(ctx)
	if cfg == nil || cfg.App.URL == "" {
		return false
	}
	gen := &urls.Generator{
		Root:         cfg.App.URL,
		Key:          cfg.App.Key,
		PreviousKeys: cfg.App.PreviousKeys,
		Now:          func() time.Time { return date.Now(ctx) },
	}
	return gen.Verify(parsed) == nil
}

func buildFoundBooking(ctx context.Context, prop *models.Property, kiosk *models.Kiosk, stay models.Stay) (BookingView, error) {
	if expired, err := IsWalkInHoldExpired(ctx, prop.ID, stay); err != nil {
		return BookingView{}, err
	} else if expired {
		return BookingView{}, ErrHoldExpired
	}

	var win WindowState
	if stay.Status == models.StayCheckedIn {
		if _, ok, err := OpenBusinessDate(ctx, prop.ID); err != nil {
			return BookingView{}, err
		} else if !ok {
			return BookingView{}, ErrNotOpen
		}
		win = WindowOpen
	} else {
		var err error
		win, err = StayWindow(ctx, prop, stay)
		if err != nil {
			return BookingView{}, err
		}
		if win == WindowNotLive {
			return BookingView{}, ErrNotOpen
		}
		if win != WindowOpen && win != WindowEarly {
			return BookingView{}, ErrBookingNotFound
		}
	}

	guest, err := StayGuest(ctx, prop.ID, stay)
	if err != nil {
		return BookingView{}, err
	}
	guestName := ""
	if guest != nil {
		guestName = guest.Name
	}
	unitTypeName, err := db.SelectOne[string](ctx, "select name from unit_types where property_id = ? and id = ?", prop.ID, stay.UnitTypeID)
	if err != nil {
		return BookingView{}, err
	}
	steps, err := computeStepsRequired(ctx, prop, stay, guest)
	if err != nil {
		return BookingView{}, err
	}
	view := BookingView{
		StayID: stay.ID, BookingRef: stay.Reference, GuestName: guestName,
		Arrival: stay.ArrivalDate.String(), Departure: stay.DepartureDate.String(),
		UnitType: unitTypeName, StepsRequired: steps, Status: string(stay.Status),
	}
	return populateBookingState(ctx, prop, kiosk, stay, win, view)
}

func populateBookingState(ctx context.Context, prop *models.Property, kiosk *models.Kiosk, stay models.Stay, win WindowState, view BookingView) (BookingView, error) {
	if stay.Status != models.StayCheckedIn {
		open := win == WindowOpen && CheckInTimeReached(ctx, prop, stay)
		view.CheckInOpen = open
		if !open {
			opens := CheckInOpensAt(ctx, prop, stay).Format(time.RFC3339)
			view.CheckInOpensAt = &opens
		}
		return view, nil
	}
	view.CheckInOpen = true
	checkOutOpen, err := CheckOutWindowOpen(ctx, prop, stay)
	if err != nil {
		return BookingView{}, err
	}
	view.CheckOutOpen = checkOutOpen
	view.KeyAvailable = HasOwnKioskKeyAccess(stay, kiosk.ID, date.Now(ctx))
	if view.KeyAvailable {
		roomNum, err := StayRoomNumber(ctx, prop.ID, stay)
		if err != nil {
			return BookingView{}, err
		}
		view.RoomNumber = roomNum
	}
	return view, nil
}

func computeStepsRequired(ctx context.Context, prop *models.Property, stay models.Stay, guest *models.Guest) (StepsRequired, error) {
	needsNat, err := stayNeedsNationality(ctx, prop.ID, stay, guest)
	if err != nil {
		return StepsRequired{}, err
	}
	hasDoc := false
	if guest != nil {
		hasDoc, err = db.SelectOne[bool](ctx, "select exists(select 1 from guest_identity_documents where property_id = ? and guest_id = ?)", prop.ID, guest.ID)
		if err != nil {
			return StepsRequired{}, err
		}
	}
	hasTerms, err := hasActiveRegistrationTermsForStay(ctx, prop, stay)
	if err != nil {
		return StepsRequired{}, err
	}
	cardSigned := false
	if hasTerms {
		cardSigned, err = hasSignedRegistrationCard(ctx, prop.ID, stay.ID)
		if err != nil {
			return StepsRequired{}, err
		}
	}
	return StepsRequired{
		ID:               !hasDoc || needsNat,
		RegistrationCard: hasTerms && !cardSigned,
	}, nil
}

func stayNeedsNationality(ctx context.Context, propertyID int64, stay models.Stay, guest *models.Guest) (bool, error) {
	if guest != nil && guest.NationalityCode != nil && strings.TrimSpace(*guest.NationalityCode) != "" {
		return false, nil
	}
	return ledger.HasEnabledForeignOnlyTax(ctx, propertyID)
}
