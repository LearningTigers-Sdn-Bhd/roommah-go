package kiosk

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/actions/guestapp"
	"app/actions/inventory"
	"app/actions/ledger"
	"app/models"
)

var (
	ErrConciergeWalkInDisabled = errors.New("Walk-in booking is off for this property. Contact your host to make a booking.")
	ErrConciergeWalkInSearch   = errors.New("Choose 1 to 8 adults and 1 to 14 nights, or a valid day-use time today.")
	ErrConciergeWalkInGone     = errors.New("That unit is no longer available. Search again for another unit.")
	ErrConciergeWalkInPrice    = errors.New("That rate has changed. Search again to review the current price.")
	ErrConciergeWalkInCapacity = errors.New("Too many guests are holding rooms. Search again in a few minutes.")
)

type ConciergeWalkInSearch struct {
	RoomTypeID int64  `json:"unit_type_id"`
	Nights     int    `json:"nights"`
	Adults     int    `json:"adults"`
	Start      string `json:"start_time"`
	Hours      int    `json:"hours"`
	DayUse     bool   `json:"day_use"`
}

type ConciergeWalkInOffer struct {
	UnitTypeID int64           `json:"unitTypeId"`
	Name       string          `json:"name"`
	Total      numeric.Decimal `json:"total"`
	Version    string          `json:"version"`
	planID     int64
	unitID     *int64
}

func ConciergeWalkInOffers(ctx context.Context, p *models.Property, search ConciergeWalkInSearch) ([]ConciergeWalkInOffer, error) {
	if search.Adults < 1 || search.Adults > 8 {
		return nil, ErrConciergeWalkInSearch
	}
	if search.DayUse {
		return conciergeDayUseOffers(ctx, p, search)
	}
	if search.Nights < 1 || search.Nights > 14 {
		return nil, ErrConciergeWalkInSearch
	}
	base := WalkInSearch{Arrival: p.BusinessDate, Departure: p.BusinessDate.AddDays(search.Nights), Adults: search.Adults}
	rows, err := findWalkInOffers(ctx, p, base, search.RoomTypeID)
	if err != nil {
		return nil, err
	}
	offers := make([]ConciergeWalkInOffer, 0, len(rows))
	for _, row := range rows {
		if !row.available || row.unitType.IsBedType() {
			continue
		}
		offer := ConciergeWalkInOffer{UnitTypeID: row.unitType.ID, Name: row.unitType.Name, Total: row.total, planID: row.plan.ID}
		offer.Version = walkInFingerprint(p, search, offer)
		offers = append(offers, offer)
	}
	return offers, nil
}

func walkInFingerprint(p *models.Property, search ConciergeWalkInSearch, offer ConciergeWalkInOffer) string {
	key := fmt.Sprintf("%d/%s/%t/%d/%d/%s/%d/%d/%d/%s", p.ID, p.BusinessDate, search.DayUse, search.Nights,
		search.Adults, search.Start, search.Hours, offer.UnitTypeID, offer.planID, offer.Total)
	return walkInDigest(key)
}

func walkInDigest(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}

func BookConciergeWalkIn(ctx context.Context, p *models.Property, search ConciergeWalkInSearch, guest ledger.GuestInput, key, version string) (models.Stay, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Stay, error) {
		locked, err := db.SelectOne[models.Property](ctx, "select * from properties where id = ? for update", p.ID)
		if err != nil {
			return models.Stay{}, err
		}
		settings, err := guestapp.LoadConciergeSettings(ctx, &locked)
		if err != nil {
			return models.Stay{}, err
		}
		if locked.Status != models.PropertyLive || !settings.WalkInEnabled {
			return models.Stay{}, ErrConciergeWalkInDisabled
		}
		digest := walkInDigest(key)
		prior, err := model.Query[models.Stay]().WhereEq("property_id", p.ID).WhereEq("concierge_walk_in_key", digest).First(ctx)
		if err == nil || !db.IsNotFound(err) {
			return prior, err
		}
		return bookConciergeWalkInLocked(ctx, &locked, search, guest, settings, digest, version)
	})
}

func bookConciergeWalkInLocked(ctx context.Context, p *models.Property, search ConciergeWalkInSearch, guest ledger.GuestInput, settings models.PropertyConciergeSetting, digest, version string) (models.Stay, error) {
	if search.RoomTypeID <= 0 {
		return models.Stay{}, ErrConciergeWalkInSearch
	}
	if err := ledger.EnsureBusinessDateOpen(ctx, p.ID, p.BusinessDate); err != nil {
		return models.Stay{}, err
	}
	if _, err := ledger.LockUnitType(ctx, p.ID, search.RoomTypeID); err != nil {
		return models.Stay{}, err
	}
	count, err := model.Query[models.Stay]().WhereEq("property_id", p.ID).WhereNotNull("concierge_walk_in_key").
		WhereEq("status", models.StayConfirmed).Where("kiosk_walk_in_expires_at", ">", date.Now(ctx)).Count(ctx)
	if err != nil {
		return models.Stay{}, err
	}
	if count >= 10 {
		return models.Stay{}, ErrConciergeWalkInCapacity
	}
	rows, err := ConciergeWalkInOffers(ctx, p, search)
	if err != nil {
		return models.Stay{}, err
	}
	if len(rows) == 0 {
		return models.Stay{}, ErrConciergeWalkInGone
	}
	offer := rows[0]
	if version != offer.Version {
		return models.Stay{}, ErrConciergeWalkInPrice
	}
	return persistConciergeWalkIn(ctx, p, search, guest, settings, digest, offer)
}

func persistConciergeWalkIn(ctx context.Context, p *models.Property, search ConciergeWalkInSearch, guest ledger.GuestInput, settings models.PropertyConciergeSetting, digest string, offer ConciergeWalkInOffer) (models.Stay, error) {
	source, err := activeWalkInSource(ctx, p.ID)
	if err != nil {
		return models.Stay{}, err
	}
	if !search.DayUse {
		units, err := inventory.FreeUnits(ctx, p.ID, offer.UnitTypeID, p.BusinessDate, p.BusinessDate.AddDays(search.Nights))
		if err != nil {
			return models.Stay{}, err
		}
		offer.unitID, err = chooseConciergeWalkInUnit(ctx, p.ID, units)
		if err != nil {
			return models.Stay{}, err
		}
	}
	person, err := ledger.CreateGuest(ctx, p, nil, guest)
	if err != nil {
		return models.Stay{}, err
	}
	input := ledger.CreateStayInput{
		UnitTypeID: offer.UnitTypeID, UnitID: offer.unitID, RatePlanID: offer.planID, BookingSourceID: &source.ID,
		ArrivalDate: p.BusinessDate, DepartureDate: p.BusinessDate.AddDays(search.Nights), Adults: search.Adults, GuestID: &person.ID,
	}
	if search.DayUse {
		input.StayType, input.StartTime, input.Hours = models.StayDayUse, search.Start, search.Hours
		input.DepartureDate = input.ArrivalDate
	}
	stay, err := ledger.CreateGuestWalkInTx(ctx, p, input)
	if err != nil {
		return stay, err
	}
	stay.ConciergeWalkInKey = &digest
	due, err := checkInShortfall(ctx, p, stay, settings.SecurityDepositAmount)
	if err != nil {
		return stay, err
	}
	if due.Sign() > 0 {
		stay.KioskWalkInExpiresAt = new(date.Now(ctx).Add(WalkInHoldDuration))
	}
	if err := model.Save(ctx, &stay); err != nil {
		return stay, err
	}
	if err := core.LogActivity(ctx, &p.ID, nil, "concierge.walk_in_booked", "stay", stay.ID, nil); err != nil {
		return stay, err
	}
	if due.Sign() == 0 {
		return stay, ledger.AnnounceGuestWalkInTx(ctx, p, stay)
	}
	return stay, nil
}

func chooseConciergeWalkInUnit(ctx context.Context, propertyID int64, units []models.Unit) (*int64, error) {
	if len(units) == 0 {
		return nil, ErrConciergeWalkInGone
	}
	linked, err := db.Select[int64](ctx, "select unit_id from door_locks where property_id = ? and unit_id is not null", propertyID)
	if err != nil {
		return nil, err
	}
	for _, unit := range units {
		for _, id := range linked {
			if id == unit.ID {
				return &unit.ID, nil
			}
		}
	}
	return &units[0].ID, nil
}
