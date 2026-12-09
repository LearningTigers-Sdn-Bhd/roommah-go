package ledger

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/actions/inventory"
	"app/models"
)

var (
	ErrGroupUnitsRequired = errors.New("Select between 1 and 50 units for this reservation.")
	ErrGroupBookerInvalid = errors.New("Select a current guest profile from this property.")
	ErrGroupBillingMode   = errors.New("Select a valid billing mode.")
	ErrGroupNotFound      = errors.New("Reservation group was not found.")
)

type CreateStayGroupInput struct {
	CompanyPortal        bool
	BookerID             int64
	Name                 *string
	BillingMode          models.BillingMode
	CreditOverrideReason *string
	CompanyID            *int64
	BookingSourceID      *int64
	ExternalReference    *string
	Units                []CreateStayInput
}

type GroupUnitError struct {
	Index int
	Err   error
}

func (e *GroupUnitError) Error() string { return fmt.Sprintf("Unit %d: %s", e.Index+1, e.Err) }
func (e *GroupUnitError) Unwrap() error { return e.Err }

func CreateStayGroup(ctx context.Context, prop *models.Property, actor *models.User, input CreateStayGroupInput) (models.StayGroup, error) {
	limit := 50
	if input.CompanyPortal {
		limit = 99
	}
	if len(input.Units) == 0 || len(input.Units) > limit {
		return models.StayGroup{}, ErrGroupUnitsRequired
	}
	if !input.BillingMode.Valid() {
		return models.StayGroup{}, ErrGroupBillingMode
	}
	var stays []models.Stay
	group, err := db.TransactionValue(ctx, func(ctx context.Context) (models.StayGroup, error) {
		guest, err := findGroupBooker(ctx, prop.ID, input.BookerID)
		if err != nil {
			return models.StayGroup{}, err
		}
		if err := lockGroupUnitTypes(ctx, prop.ID, input.Units); err != nil {
			return models.StayGroup{}, err
		}
		expandedUnits, err := expandGroupUnitInputsTx(ctx, prop, input.Units)
		if err != nil {
			return models.StayGroup{}, err
		}
		if len(expandedUnits) == 0 || len(expandedUnits) > limit {
			return models.StayGroup{}, ErrGroupUnitsRequired
		}
		input.Units = expandedUnits
		group, err := insertStayGroup(ctx, prop, input)
		if err != nil {
			return group, err
		}
		stays, err = createStayGroupMembers(ctx, prop, actor, group, guest, input)
		if err != nil {
			return group, err
		}
		if group.CompanyID != nil {
			if err := checkNewGroupCredit(ctx, prop, actor, group, input.CreditOverrideReason); err != nil {
				return group, err
			}
		}
		if err := setReservationPaymentSchedule(ctx, prop, &group); err != nil {
			return group, err
		}
		if err := syncGroupRouting(ctx, prop, group); err != nil {
			return group, err
		}
		if input.CompanyPortal {
			if err := routePortalAddOns(ctx, prop, actor, group); err != nil {
				return group, err
			}
		}
		if err := RecordBookingWebhook(ctx, prop, stays[0], models.WebhookBookingCreated); err != nil {
			return group, err
		}
		return group, core.LogActivity(ctx, &prop.ID, actor, "reservation.group_created", "stay_group", group.ID, nil)
	})
	if err != nil {
		return models.StayGroup{}, err
	}
	return group, publishStayGroupBookings(ctx, prop, actor, stays, input.CompanyPortal)
}

func publishStayGroupBookings(ctx context.Context, prop *models.Property, actor *models.User, stays []models.Stay, afterCommit bool) error {
	if afterCommit {
		return db.AfterCommit(ctx, func(ctx context.Context) error {
			for _, stay := range stays {
				publishStaffBooking(ctx, prop, actor, stay)
			}
			return nil
		})
	}
	for _, stay := range stays {
		publishStaffBooking(ctx, prop, actor, stay)
	}
	return nil
}

func createStayGroupMembers(ctx context.Context, prop *models.Property, actor *models.User, group models.StayGroup, guest models.Guest, input CreateStayGroupInput) ([]models.Stay, error) {
	partyByPlan := make(map[int64]*inventory.QuoteParty)
	for _, unit := range input.Units {
		party := partyByPlan[unit.RatePlanID]
		if party == nil {
			party = &inventory.QuoteParty{}
			partyByPlan[unit.RatePlanID] = party
		}
		party.Adults += unit.Adults
		party.ChildAges = append(party.ChildAges, unit.ChildAges...)
	}
	stays := make([]models.Stay, 0, len(input.Units))
	for i, unit := range input.Units {
		unit.packageParty = partyByPlan[unit.RatePlanID]
		lead := guest
		if input.CompanyPortal && unit.GuestID != nil && *unit.GuestID != guest.ID {
			var err error
			lead, err = findGroupBooker(ctx, prop.ID, *unit.GuestID)
			if err != nil {
				return nil, err
			}
		}
		stay, err := createGroupMember(ctx, prop, actor, group, lead, unit)
		if err != nil {
			return nil, &GroupUnitError{Index: i, Err: err}
		}
		stays = append(stays, stay)
	}
	return stays, nil
}

func lockGroupUnitTypes(ctx context.Context, propertyID int64, units []CreateStayInput) error {
	lineByID := make(map[int64]int, len(units))
	ids := make([]int64, 0, len(units))
	for i, unit := range units {
		if _, seen := lineByID[unit.UnitTypeID]; !seen {
			lineByID[unit.UnitTypeID] = i
			ids = append(ids, unit.UnitTypeID)
		}
	}
	slices.Sort(ids)
	for _, id := range ids {
		if _, err := LockUnitType(ctx, propertyID, id); err != nil {
			return &GroupUnitError{Index: lineByID[id], Err: err}
		}
	}
	return nil
}

func insertStayGroup(ctx context.Context, prop *models.Property, input CreateStayGroupInput) (models.StayGroup, error) {
	if _, err := bookingCompany(ctx, prop.ID, input.CompanyID); err != nil {
		return models.StayGroup{}, err
	}
	if err := validateBookingSource(ctx, prop.ID, input.BookingSourceID, input.ExternalReference); err != nil {
		return models.StayGroup{}, err
	}
	ref, err := NextStayReference(ctx, prop.ID, prop.Code)
	if err != nil {
		return models.StayGroup{}, err
	}
	group := models.StayGroup{
		PropertyID: prop.ID, BookerID: input.BookerID, Reference: ref, Name: core.TrimOptional(input.Name),
		CompanyID:   input.CompanyID,
		BillingMode: input.BillingMode, BookingSourceID: input.BookingSourceID, ExternalReference: core.TrimOptional(input.ExternalReference),
	}
	err = model.Create(ctx, &group)
	return group, err
}

func findGroupBooker(ctx context.Context, propertyID, guestID int64) (models.Guest, error) {
	guest, err := model.Query[models.Guest]().WhereEq("property_id", propertyID).WhereEq("id", guestID).
		WhereNull("anonymized_at").WhereNull("merged_into_id").First(ctx)
	if db.IsNotFound(err) {
		return models.Guest{}, ErrGroupBookerInvalid
	}
	return guest, err
}

func FindStayGroup(ctx context.Context, propertyID, groupID int64) (models.StayGroup, error) {
	return model.Query[models.StayGroup]().WhereEq("property_id", propertyID).WhereEq("id", groupID).First(ctx)
}

func LockStayGroup(ctx context.Context, propertyID, groupID int64) (models.StayGroup, error) {
	return db.SelectOne[models.StayGroup](ctx, "select * from stay_groups where property_id = ? and id = ? for update", propertyID, groupID)
}

func AddStayGroupUnit(ctx context.Context, prop *models.Property, actor *models.User, groupID int64, unit CreateStayInput) (models.Stay, error) {
	// Whole-dorm and multi-bed lines are only validated by the group-create expansion.
	if unit.WholeUnitID != nil || unit.Beds > 1 || len(unit.BedIDs) > 1 {
		return models.Stay{}, ErrGroupAddOneLine
	}
	stay, err := db.TransactionValue(ctx, func(ctx context.Context) (models.Stay, error) {
		group, err := LockStayGroup(ctx, prop.ID, groupID)
		if db.IsNotFound(err) {
			return models.Stay{}, ErrGroupNotFound
		}
		if err != nil {
			return models.Stay{}, err
		}
		open, err := IsStayGroupOpen(ctx, prop.ID, groupID)
		if err != nil {
			return models.Stay{}, err
		}
		if !open {
			return models.Stay{}, ErrGroupClosed
		}
		guest, err := findGroupBooker(ctx, prop.ID, group.BookerID)
		if err != nil {
			return models.Stay{}, err
		}
		stay, err := createGroupMember(ctx, prop, actor, group, guest, unit)
		if err != nil {
			return stay, err
		}
		if err := syncGroupRouting(ctx, prop, group); err != nil {
			return stay, err
		}
		return stay, RecordBookingWebhook(ctx, prop, stay, models.WebhookBookingUpdated)
	})
	if err == nil {
		publishStaffBooking(ctx, prop, actor, stay)
	}
	return stay, err
}

func IsStayGroupOpen(ctx context.Context, propertyID, groupID int64) (bool, error) {
	return db.SelectOne[bool](ctx, `select exists(select 1 from stays where property_id = ? and stay_group_id = ? and status in (?, ?))`,
		propertyID, groupID, models.StayConfirmed, models.StayCheckedIn)
}

func UpdateStayGroup(ctx context.Context, prop *models.Property, actor *models.User, groupID int64, name *string, mode models.BillingMode) error {
	if !mode.Valid() {
		return ErrGroupBillingMode
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		group, err := LockStayGroup(ctx, prop.ID, groupID)
		if err != nil {
			return err
		}
		modeChanged := group.BillingMode != mode
		if modeChanged {
			if err := guardMasterMoney(ctx, prop, group.ID); err != nil {
				return err
			}
		}
		group.Name, group.BillingMode = core.TrimOptional(name), mode
		if err := model.Save(ctx, &group); err != nil {
			return err
		}
		if modeChanged {
			if err := syncGroupRouting(ctx, prop, group); err != nil {
				return err
			}
		}
		return core.LogActivity(ctx, &prop.ID, actor, "reservation.group_updated", "stay_group", group.ID, map[string]any{
			"billing_mode": mode, "group_name": group.Name,
		})
	})
}
