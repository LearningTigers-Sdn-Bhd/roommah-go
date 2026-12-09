package kiosk

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/actions/inventory"
	"app/actions/ledger"
	"app/models"
)

const WalkInHoldDuration = 10 * time.Minute

type FlexID int64

func (f *FlexID) UnmarshalJSON(data []byte) error {
	s := strings.TrimSpace(string(data))
	if strings.HasPrefix(s, "\"") && strings.HasSuffix(s, "\"") {
		var str string
		if err := json.Unmarshal(data, &str); err != nil {
			return err
		}
		v, err := strconv.ParseInt(strings.TrimSpace(str), 10, 64)
		if err != nil {
			return err
		}
		*f = FlexID(v)
		return nil
	}
	var v int64
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	*f = FlexID(v)
	return nil
}

type WalkInSearchInput struct {
	RoomTypeID FlexID `json:"room_type_id"`
	Arrival    string `json:"arrival"`
	Nights     int    `json:"nights"`
	Adults     int    `json:"adults"`
	Children   int    `json:"children"`
	ChildAges  []int  `json:"child_ages"`
}

type WalkInSearch struct {
	RoomTypeID int64
	Arrival    date.Date
	Departure  date.Date
	Nights     int
	Adults     int
	Children   int
	ChildAges  []int
}

type WalkInOption struct {
	RoomTypeID string `json:"room_type_id"`
	Name       string `json:"name"`
	Total      Money  `json:"total"`
	Available  bool   `json:"available"`
}

type WalkInQuoteView struct {
	Options []WalkInOption `json:"options"`
}

type WalkInBookedView struct {
	StayID        int64  `json:"stay_id"`
	BookingRef    string `json:"booking_ref"`
	HoldExpiresAt string `json:"hold_expires_at"`
	DepositDue    Money  `json:"deposit_due"`
}

type walkInOffer struct {
	unitType  models.UnitType
	plan      models.RatePlan
	total     numeric.Decimal
	available bool
}

func ParseWalkInSearch(in WalkInSearchInput, requireRoomType bool) (WalkInSearch, bool) {
	if requireRoomType && in.RoomTypeID <= 0 {
		return WalkInSearch{}, false
	}
	arrival, err := date.Parse(strings.TrimSpace(in.Arrival))
	if err != nil {
		return WalkInSearch{}, false
	}
	if in.Nights < 1 || in.Nights > 30 || in.Adults < 1 || in.Adults > 20 || in.Children < 0 || in.Children > 20 {
		return WalkInSearch{}, false
	}
	if len(in.ChildAges) != in.Children {
		return WalkInSearch{}, false
	}
	for _, age := range in.ChildAges {
		if age < 0 || age > 17 {
			return WalkInSearch{}, false
		}
	}
	return WalkInSearch{
		RoomTypeID: int64(in.RoomTypeID),
		Arrival:    arrival,
		Departure:  arrival.AddDays(in.Nights),
		Nights:     in.Nights,
		Adults:     in.Adults,
		Children:   in.Children,
		ChildAges:  in.ChildAges,
	}, true
}

func QuoteWalkIn(ctx context.Context, prop *models.Property, search WalkInSearch) (WalkInQuoteView, error) {
	settings, err := GetSettings(ctx, prop.ID)
	if err != nil {
		return WalkInQuoteView{}, err
	}
	if !settings.WalkInEnabled {
		return WalkInQuoteView{Options: []WalkInOption{}}, nil
	}
	offers, err := findWalkInOffers(ctx, prop, search, 0)
	if err != nil {
		return WalkInQuoteView{}, err
	}
	options := make([]WalkInOption, len(offers))
	for i, offer := range offers {
		options[i] = WalkInOption{
			RoomTypeID: strconv.FormatInt(offer.unitType.ID, 10),
			Name:       offer.unitType.Name,
			Total:      MoneyMinor(offer.total, prop.Currency),
			Available:  offer.available,
		}
	}
	return WalkInQuoteView{Options: options}, nil
}

func BookWalkIn(ctx context.Context, prop *models.Property, kiosk *models.Kiosk, search WalkInSearch) (WalkInBookedView, error) {
	settings, err := GetSettings(ctx, prop.ID)
	if err != nil {
		return WalkInBookedView{}, err
	}
	if !settings.WalkInEnabled {
		return WalkInBookedView{}, &RefusalError{Status: 409, Code: "no_room_available", Message: "Walk-in booking is disabled at this kiosk. Ask our team for help."}
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (WalkInBookedView, error) {
		return bookWalkInTx(ctx, prop, kiosk, search)
	})
}

func bookWalkInTx(ctx context.Context, prop *models.Property, kiosk *models.Kiosk, search WalkInSearch) (WalkInBookedView, error) {
	if _, err := ledger.LockUnitType(ctx, prop.ID, search.RoomTypeID); db.IsNotFound(err) {
		return WalkInBookedView{}, &RefusalError{Status: 409, Code: "no_room_available", Message: "No room is free for those dates. Ask our team for help."}
	} else if err != nil {
		return WalkInBookedView{}, err
	}

	offers, err := findWalkInOffers(ctx, prop, search, search.RoomTypeID)
	if err != nil {
		return WalkInBookedView{}, err
	}
	if len(offers) == 0 || !offers[0].available {
		return WalkInBookedView{}, &RefusalError{Status: 409, Code: "no_room_available", Message: "No room is free for those dates. Ask our team for help."}
	}
	source, err := activeWalkInSource(ctx, prop.ID)
	if db.IsNotFound(err) {
		return WalkInBookedView{}, &RefusalError{Status: 409, Code: "server_error", Message: "Walk-in booking is not configured yet. Ask our team for help."}
	}
	if err != nil {
		return WalkInBookedView{}, err
	}
	return persistWalkInStayTx(ctx, prop, kiosk, offers[0], source, search)
}

func persistWalkInStayTx(ctx context.Context, prop *models.Property, kiosk *models.Kiosk, offer walkInOffer, source models.BookingSource, search WalkInSearch) (WalkInBookedView, error) {
	guest, err := ledger.CreateGuest(ctx, prop, nil, ledger.GuestInput{Name: ""})
	if err != nil {
		return WalkInBookedView{}, err
	}
	stay, err := ledger.CreateStay(ctx, prop, nil, ledger.CreateStayInput{
		UnitTypeID: offer.unitType.ID, RatePlanID: offer.plan.ID, BookingSourceID: new(source.ID),
		ArrivalDate: search.Arrival, DepartureDate: search.Departure,
		Adults: search.Adults, Children: search.Children, ChildAges: search.ChildAges, GuestID: new(guest.ID),
	})
	if err != nil {
		return WalkInBookedView{}, &RefusalError{Status: 409, Code: "no_room_available", Message: "No room is free for those dates. Ask our team for help."}
	}
	if _, err := ledger.FindOrCreateFolio(ctx, prop, &stay); err != nil {
		return WalkInBookedView{}, err
	}
	expiresAt := date.Now(ctx).Add(WalkInHoldDuration)
	if _, err := db.Exec(ctx, "update stays set kiosk_walk_in_kiosk_id = ?, kiosk_walk_in_expires_at = ?, updated_at = now() where property_id = ? and id = ?",
		kiosk.ID, expiresAt, prop.ID, stay.ID); err != nil {
		return WalkInBookedView{}, err
	}
	if err := core.LogActivity(ctx, new(prop.ID), nil, "kiosk.walk_in_booked", "stay", stay.ID, map[string]any{"kiosk_id": kiosk.ID}); err != nil {
		return WalkInBookedView{}, err
	}
	_ = core.NotifyWalkInBooked(ctx, prop, stay, kiosk.Name)
	shortfall, err := CheckInShortfall(ctx, prop, stay)
	if err != nil {
		return WalkInBookedView{}, err
	}
	return WalkInBookedView{
		StayID: stay.ID, BookingRef: stay.Reference,
		HoldExpiresAt: expiresAt.UTC().Format(time.RFC3339), DepositDue: MoneyMinor(shortfall, prop.Currency),
	}, nil
}

func findWalkInOffers(ctx context.Context, prop *models.Property, search WalkInSearch, onlyUnitTypeID int64) ([]walkInOffer, error) {
	biz, ok, err := OpenBusinessDate(ctx, prop.ID)
	if err != nil || !ok || search.Arrival.Before(biz) {
		return nil, err
	}

	q := model.Query[models.UnitType]().WhereEq("property_id", prop.ID).WhereNull("archived_at").
		Where("max_adults", ">=", search.Adults).Where("max_children", ">=", search.Children).
		OrderBy("position").OrderBy("id")
	if onlyUnitTypeID > 0 {
		q = q.WhereEq("id", onlyUnitTypeID)
	}
	types, err := q.Get(ctx)
	if err != nil {
		return nil, err
	}

	var offers []walkInOffer
	for _, ut := range types {
		if ut.IsBedType() && (search.Adults != 1 || search.Children != 0) {
			continue
		}
		best, found, err := cheapestWalkInOffer(ctx, prop, ut, search)
		if err != nil {
			return nil, err
		}
		if found {
			offers = append(offers, best)
		}
	}
	return offers, nil
}

func cheapestWalkInOffer(ctx context.Context, prop *models.Property, ut models.UnitType, search WalkInSearch) (walkInOffer, bool, error) {
	plans, err := db.Select[models.RatePlan](ctx, `
		select p.* from rate_plans p
		where p.property_id = ? and p.active and p.archived_at is null
		  and p.company_access = 'everyone' and p.pricing_basis <> 'day_use'
		  and (p.unit_type_id = ? or exists(select 1 from rate_plan_unit_types l where l.rate_plan_id = p.id and l.unit_type_id = ?))
		order by p.id asc
	`, prop.ID, ut.ID, ut.ID)
	if err != nil {
		return walkInOffer{}, false, err
	}

	avail, err := walkInUnitAvailable(ctx, prop.ID, ut, search.Arrival, search.Departure)
	if err != nil {
		return walkInOffer{}, false, err
	}

	var best walkInOffer
	found := false
	for _, plan := range plans {
		if plan.IsDayPackage() {
			continue
		}
		total, err := ledger.QuotePortalUnit(ctx, prop, ut, ledger.CreateStayInput{
			UnitTypeID: ut.ID, RatePlanID: plan.ID,
			ArrivalDate: search.Arrival, DepartureDate: search.Departure,
			Adults: search.Adults, Children: search.Children, ChildAges: search.ChildAges,
		})
		if err != nil {
			continue
		}
		if !found || total.Cmp(best.total) < 0 {
			best = walkInOffer{unitType: ut, plan: plan, total: total, available: avail}
			found = true
		}
	}
	return best, found, nil
}

func walkInUnitAvailable(ctx context.Context, propertyID int64, ut models.UnitType, arrival, departure date.Date) (bool, error) {
	if ut.IsBedType() {
		beds, err := inventory.FreeBeds(ctx, propertyID, ut.ID, arrival, departure)
		return len(beds) > 0, err
	}
	units, err := inventory.FreeUnits(ctx, propertyID, ut.ID, arrival, departure)
	return len(units) > 0, err
}

func activeWalkInSource(ctx context.Context, propertyID int64) (models.BookingSource, error) {
	return model.Query[models.BookingSource]().
		WhereEq("property_id", propertyID).WhereEq("type", models.SourceWalkIn).
		WhereEq("is_active", true).WhereNull("deleted_at").OrderBy("id").First(ctx)
}
