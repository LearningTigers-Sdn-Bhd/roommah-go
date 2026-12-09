package ledger

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/actions/inventory"
	"app/events"
	"app/models"
)

const shortCodeAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

type CreateStayInput struct {
	deferBookingAnnouncement bool
	DayUseWalkIn             *DayUseWalkIn
	StayType                 models.StayType
	StartTime                string
	Hours                    int
	dayUse                   *dayUseBooking
	packageParty             *inventory.QuoteParty
	packageLeg               bool
	PackageActivities        []StayPackageActivityInput

	FreeStayKind              models.FreeStayKind
	OwnerUseOwnerID           *int64
	TestBooking               bool
	UnitTypeID                int64
	UnitID                    *int64
	BedID                     *int64
	WholeUnitID               *int64
	Beds                      int
	BedIDs                    []int64
	RatePlanID                int64
	BookingSourceID           *int64
	MarketSegmentID           *int64
	SalesPersonID             *int64
	ExternalReference         *string
	ArrivalDate               date.Date
	DepartureDate             date.Date
	Adults                    int
	Children                  int
	ChildAges                 []int
	StayGroupID               *int64
	CreditOverrideReason      *string
	CompanyID                 *int64
	DiscountID                *int64
	OverrideTotal             *numeric.Decimal
	OverrideReason            *string
	LateArrivalExpected       bool
	AddOns                    []StayAddOnInput
	DeclinedAutoAddOns        []int64
	GuestName                 string
	GuestID                   *int64
	CreateGuestAnyway         bool
	GuestEmail                *string
	GuestPhone                *string
	Notes                     *string
	Remarks                   map[models.RemarkKind]string
	AllowRestrictionOverride  bool
	RestrictionOverrideReason *string
}

func CreateStay(ctx context.Context, prop *models.Property, actor *models.User, input CreateStayInput) (models.Stay, error) {
	if input.DayUseWalkIn != nil && input.StayType != models.StayDayUse {
		return models.Stay{}, ErrDayUseAction
	}
	if input.StayType == models.StayDayUse {
		input.DepartureDate = input.ArrivalDate
	} else if (input.StayType != "" && input.StayType != models.StayOvernight) || !input.DepartureDate.After(input.ArrivalDate) {
		return models.Stay{}, inventory.ErrInvalidStayDates
	}

	stay, err := db.TransactionValue(ctx, func(ctx context.Context) (models.Stay, error) {
		return createStayTx(ctx, prop, actor, input)
	})
	if err != nil {
		return models.Stay{}, err
	}

	if input.DayUseWalkIn != nil {
		dispatchPostStayTransitionEffects(ctx, prop, actor, stay, stay.Status)
	} else {
		publishStaffBooking(ctx, prop, actor, stay)
	}
	return stay, nil
}

func createStayTx(ctx context.Context, prop *models.Property, actor *models.User, input CreateStayInput) (models.Stay, error) {
	unitType, err := LockUnitType(ctx, prop.ID, input.UnitTypeID)
	if err != nil {
		return models.Stay{}, err
	}
	isChildBed := input.StayType != models.StayDayUse && inventory.IsChildBed(unitType, input.Adults, input.Children)
	if !isChildBed && (input.Adults < 1 || input.Adults > unitType.MaxAdults) {
		return models.Stay{}, inventory.ErrAdultsExceedUnitMax
	}

	plan, err := FindActiveRatePlan(ctx, prop.ID, unitType.ID, input.RatePlanID)
	if err != nil {
		return models.Stay{}, err
	}
	if err := inventory.CheckPackageDeskRate(ctx, plan, input.CompanyID); err != nil {
		return models.Stay{}, err
	}
	if plan.IsPackage() && unitType.MaxChildren > 0 && input.Children > unitType.MaxChildren && !unitType.IsBedType() {
		return models.Stay{}, inventory.ErrChildAgesInvalid
	}
	if err := validateBookingSource(ctx, prop.ID, input.BookingSourceID, input.ExternalReference); err != nil {
		return models.Stay{}, err
	}
	quote, unitID, err := prepareStaffStay(ctx, prop, plan, unitType, &input)
	if err != nil {
		return models.Stay{}, err
	}

	guest, err := bookingGuest(ctx, prop, actor, input)
	if err != nil {
		return models.Stay{}, err
	}

	stay, err := InsertStayAndNights(ctx, prop, actor, unitType, unitID, plan, guest, quote, input)
	if err != nil {
		return stay, err
	}
	if err := saveStaffBookingAddOns(ctx, prop, actor, stay, input); err != nil {
		return stay, err
	}
	if err := saveStayPackageActivitiesTx(ctx, prop, stay, plan, input.PackageActivities); err != nil {
		return stay, err
	}
	if input.CompanyID != nil {
		if err := updateStayCompanyTx(ctx, prop, actor, &stay, input.CompanyID, creditCreateBooking, input.CreditOverrideReason); err != nil {
			return stay, err
		}
	}
	if !input.deferBookingAnnouncement {
		if err := RecordBookingWebhook(ctx, prop, stay, models.WebhookBookingCreated); err != nil {
			return stay, err
		}
	}
	if input.DayUseWalkIn != nil {
		return completeDayUseWalkInTx(ctx, prop, actor, stay, *input.DayUseWalkIn)
	}
	return stay, nil
}

func publishStaffBooking(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay) {
	confirmKey := fmt.Sprintf("booking_confirmation:%d", stay.ID)
	_, _ = QueueGuestEmail(ctx, prop, actor, stay.ID, models.EmailBookingConfirmation, GuestEmailOptions{
		IdempotencyKey: &confirmKey, SkipIfNoEmail: true,
	})
	_ = core.NotifyBookingCreated(ctx, prop, actor, stay)
	if stay.IsDayUse() {
		return
	}
	_ = event.Dispatch(ctx, events.ChannelARIDirty{
		PropertyID: prop.ID, UnitTypeID: stay.UnitTypeID, Kind: models.ARIKindAvailability,
		From: stay.ArrivalDate, To: stay.DepartureDate.AddDays(-1),
	})
}

func LockUnitType(ctx context.Context, propertyID, unitTypeID int64) (models.UnitType, error) {
	return db.SelectOne[models.UnitType](
		ctx,
		"select * from unit_types where id = ? and property_id = ? and archived_at is null for update",
		unitTypeID, propertyID,
	)
}

func FindActiveRatePlan(ctx context.Context, propertyID, unitTypeID, ratePlanID int64) (models.RatePlan, error) {
	plan, err := model.Query[models.RatePlan]().
		WhereEq("id", ratePlanID).
		WhereEq("property_id", propertyID).
		WhereEq("active", true).
		WhereNull("archived_at").
		First(ctx)
	if db.IsNotFound(err) {
		return models.RatePlan{}, inventory.ErrRatePlanMismatch
	}
	if err != nil {
		return models.RatePlan{}, err
	}
	linked, err := inventory.IsPlanLinkedToUnitType(ctx, plan.ID, unitTypeID)
	if err != nil {
		return models.RatePlan{}, err
	}
	if !linked {
		return models.RatePlan{}, inventory.ErrRatePlanMismatch
	}

	return plan, nil
}

func validateBookingSource(ctx context.Context, propertyID int64, sourceID *int64, externalRef *string) error {
	if sourceID == nil {
		return nil
	}
	src, err := model.Query[models.BookingSource]().
		WhereEq("id", *sourceID).WhereEq("property_id", propertyID).
		WhereEq("is_active", true).WhereNull("deleted_at").First(ctx)
	if db.IsNotFound(err) {
		return inventory.ErrBookingSourceInvalid
	}
	if err != nil {
		return err
	}
	if src.Type.RequiresExternalReference() && core.TrimOptional(externalRef) == nil {
		return inventory.ErrExternalReferenceRequired
	}
	return nil
}

func CheckStayRestrictions(ctx context.Context, planID, unitTypeID int64, input CreateStayInput) error {
	violations, err := inventory.CheckRestrictions(ctx, planID, unitTypeID, input.ArrivalDate, input.DepartureDate)
	if err != nil || len(violations) == 0 {
		return err
	}
	if input.AllowRestrictionOverride && core.TrimOptional(input.RestrictionOverrideReason) != nil {
		return nil
	}
	return inventory.ErrRestrictionBlocked
}

func pickUnitForStay(ctx context.Context, propertyID, unitTypeID int64, requested *int64, arrival, departure date.Date) (*int64, error) {
	if requested != nil {
		unit, err := model.Query[models.Unit]().
			WhereEq("id", *requested).WhereEq("property_id", propertyID).
			WhereEq("unit_type_id", unitTypeID).WhereEq("status", models.UnitAvailable).
			WhereNull("archived_at").First(ctx)
		if db.IsNotFound(err) {
			return nil, inventory.ErrUnitNotAvailable
		}
		if err != nil {
			return nil, err
		}
		free, err := inventory.IsUnitFree(ctx, propertyID, unit.ID, arrival, departure)
		if err != nil {
			return nil, err
		}
		if !free {
			return nil, inventory.ErrUnitNotAvailable
		}
		return new(unit.ID), nil
	}

	avail, err := inventory.UnitTypeAvailability(ctx, propertyID, []int64{unitTypeID}, arrival, departure)
	if err != nil {
		return nil, err
	}
	if inventory.AvailableForStay(avail[unitTypeID]) <= 0 {
		return nil, inventory.ErrNoAvailability
	}
	autoOn, err := autoAssignUnitsEnabled(ctx, propertyID)
	if err != nil || !autoOn {
		return nil, err
	}
	freeUnits, err := inventory.FreeUnitsInAutoAssignOrder(ctx, propertyID, unitTypeID, 0, arrival, departure)
	if err != nil || len(freeUnits) == 0 {
		return nil, err
	}
	return new(freeUnits[0].ID), nil
}

func GenerateShortCode(ctx context.Context, propertyID int64) (string, error) {
	maxIdx := big.NewInt(int64(len(shortCodeAlphabet)))
	for range 5 {
		buf := make([]byte, 6)
		for i := range 6 {
			n, err := rand.Int(rand.Reader, maxIdx)
			if err != nil {
				return "", err
			}
			buf[i] = shortCodeAlphabet[n.Int64()]
		}
		code := string(buf)
		exists, err := db.SelectOne[bool](ctx, "select exists(select 1 from stays where property_id = ? and short_code = ?)", propertyID, code)
		if err != nil {
			return "", err
		}
		if !exists {
			return code, nil
		}
	}
	return "", errors.New("could not allocate unique reservation short code")
}
