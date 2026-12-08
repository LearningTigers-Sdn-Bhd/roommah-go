package portal

import (
	"context"
	"errors"
	"net/mail"
	"slices"
	"strings"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/inventory"
	"app/actions/ledger"
	"app/models"
)

var (
	ErrBookingLines     = errors.New("Enter 1 to 20 booking lines and name a lead guest for each unit, up to 99 units.")
	ErrBookingReference = errors.New("Use at most 200 characters for the group name and 255 for the booking reference.")
	ErrGuestDetails     = errors.New("Enter a valid name, email and country code for each guest.")
	ErrPlanUnavailable  = errors.New("This rate plan is unavailable. Choose a rate plan from the offers.")
	ErrPriceChanged     = errors.New("The price has changed. Review the latest offers and confirm again.")
)

type GuestInput struct {
	DocumentType   models.IdentityDocumentType `json:"id_type,omitempty" db:"-"`
	DocumentNumber string                      `json:"id_number,omitempty" db:"-"`
	Name           string                      `json:"name"`
	Email          *string                     `json:"email"`
	Phone          *string                     `json:"phone"`
	Nationality    *string                     `json:"nationality_code"`
	BirthDate      *date.Date                  `json:"date_of_birth"`
	Gender         *models.Gender              `json:"gender"`
	Address        *string                     `json:"address_line1"`
	City           *string                     `json:"city"`
	Country        *string                     `json:"country_code"`
}

func (input GuestInput) LedgerInput() ledger.GuestInput {
	return ledger.GuestInput{Name: input.Name, Email: input.Email, Phone: input.Phone, NationalityCode: input.Nationality,
		DateOfBirth: input.BirthDate, Gender: input.Gender, AddressLine1: input.Address, City: input.City, CountryCode: input.Country}
}

type BookingLine struct {
	RatePlanID int64        `json:"rate_plan_id"`
	UnitTypeID int64        `json:"unit_type_id"`
	Adults     int          `json:"adults"`
	ChildAges  []int        `json:"child_ages"`
	Rooms      int          `json:"rooms"`
	Guests     []GuestInput `json:"guests"`
}

type BookingInput struct {
	Name              *string          `json:"name"`
	Arrival           date.Date        `json:"arrival_date"`
	Departure         date.Date        `json:"departure_date"`
	ExternalReference *string          `json:"external_reference"`
	ExpectedTotal     *numeric.Decimal `json:"expected_total"`
	Lines             []BookingLine    `json:"lines"`
}

func CreateBooking(ctx context.Context, prop *models.Property, actor *models.User, companyID int64, input BookingInput) (models.StayGroup, error) {
	if err := validateBookingInput(prop, input); err != nil {
		return models.StayGroup{}, err
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (models.StayGroup, error) {
		if err := lockBookingUnitTypes(ctx, prop.ID, input.Lines); err != nil {
			return models.StayGroup{}, err
		}
		if err := lockPortalRates(ctx, prop.ID, input.Lines); err != nil {
			return models.StayGroup{}, err
		}
		company, err := lockActiveCompany(ctx, prop.ID, companyID, actor.ID)
		if err != nil {
			return models.StayGroup{}, err
		}
		batch, err := prepareBookingGroup(ctx, prop, actor, company, input)
		if err != nil {
			return models.StayGroup{}, err
		}
		group, err := ledger.CreateStayGroup(ctx, prop, actor, batch)
		if err != nil {
			return group, err
		}
		total, err := quotedBookingTotal(ctx, prop.ID, group.ID)
		if err != nil {
			return group, err
		}
		if input.ExpectedTotal == nil || !total.Equal(*input.ExpectedTotal) {
			return group, ErrPriceChanged
		}
		return group, ledger.NotifyPortalBooking(ctx, prop, actor, group, models.NotifPortalBookingCreated)
	})
}

func validateBookingInput(prop *models.Property, input BookingInput) error {
	if (input.ExternalReference != nil && utf8.RuneCountInString(*input.ExternalReference) > 255) ||
		(input.Name != nil && utf8.RuneCountInString(*input.Name) > 200) {
		return ErrBookingReference
	}
	if len(input.Lines) == 0 || len(input.Lines) > 20 {
		return ErrBookingLines
	}
	count := 0
	for _, line := range input.Lines {
		if line.Rooms < 1 || line.Rooms > 99 || len(line.Guests) != line.Rooms {
			return ErrBookingLines
		}
		count += line.Rooms
		if count > 99 {
			return ErrBookingLines
		}
		if err := inventory.ValidateOnlineStay(prop.BusinessDate, input.Arrival, input.Departure, line.Adults, len(line.ChildAges)); err != nil {
			return err
		}
		for _, guest := range line.Guests {
			if err := validatePortalGuest(guest); err != nil {
				return err
			}
		}
	}
	return nil
}

func lockBookingUnitTypes(ctx context.Context, propertyID int64, lines []BookingLine) error {
	ids := make([]int64, 0, len(lines))
	for _, line := range lines {
		ids = append(ids, line.UnitTypeID)
	}
	slices.Sort(ids)
	for _, id := range slices.Compact(ids) {
		if _, err := ledger.LockUnitType(ctx, propertyID, id); err != nil {
			return err
		}
	}
	return nil
}

func prepareBookingGroup(ctx context.Context, prop *models.Property, actor *models.User, company models.Company, input BookingInput) (ledger.CreateStayGroupInput, error) {
	source, err := model.Query[models.BookingSource]().WhereEq("property_id", prop.ID).
		WhereEq("type", models.SourceCompany).WhereEq("is_system", true).WhereEq("is_active", true).WhereNull("deleted_at").First(ctx)
	if err != nil {
		return ledger.CreateStayGroupInput{}, err
	}
	plans, err := inventory.CompanyBookingRatePlans(ctx, prop.ID, &company.ID, inventory.CompanyRatePortal)
	if err != nil {
		return ledger.CreateStayGroupInput{}, err
	}
	batch := ledger.CreateStayGroupInput{CompanyPortal: true, CompanyID: &company.ID, BookingSourceID: &source.ID,
		ExternalReference: input.ExternalReference, Name: input.Name, BillingMode: models.BillingMasterPays}
	reserved := map[int64]bool{}
	for _, line := range input.Lines {
		if !slices.ContainsFunc(plans, func(plan inventory.CompanyRate) bool { return plan.ID == line.RatePlanID }) {
			return batch, ErrPlanUnavailable
		}
		units, err := inventory.FreeUnits(ctx, prop.ID, line.UnitTypeID, input.Arrival, input.Departure)
		if err != nil {
			return batch, err
		}
		units = slices.DeleteFunc(units, func(unit models.Unit) bool { return reserved[unit.ID] })
		if len(units) < line.Rooms {
			return batch, inventory.ErrNoAvailability
		}
		for i, guestInput := range line.Guests {
			guest, err := ledger.CreateGuest(ctx, prop, actor, guestInput.LedgerInput())
			if err != nil {
				return batch, err
			}
			if err := ledger.SavePortalGuestIdentity(ctx, prop, actor, guest.ID, guestInput.DocumentType, guestInput.DocumentNumber); err != nil {
				return batch, err
			}
			unitID := units[i].ID
			reserved[unitID] = true
			stay := line.ledgerInput(input.Arrival, input.Departure)
			stay.GuestID, stay.UnitID, stay.BookingSourceID = &guest.ID, &unitID, &source.ID
			batch.Units = append(batch.Units, stay)
		}
	}
	batch.BookerID = *batch.Units[0].GuestID
	return batch, nil
}

func (line BookingLine) ledgerInput(arrival, departure date.Date) ledger.CreateStayInput {
	return ledger.CreateStayInput{ArrivalDate: arrival, DepartureDate: departure, Adults: line.Adults,
		ChildAges: line.ChildAges, RatePlanID: line.RatePlanID, UnitTypeID: line.UnitTypeID}
}

func validatePortalGuest(guest GuestInput) error {
	if strings.TrimSpace(guest.Name) == "" || utf8.RuneCountInString(guest.Name) > 200 {
		return ErrGuestDetails
	}
	if guest.Email != nil && *guest.Email != "" {
		address, err := mail.ParseAddress(*guest.Email)
		if err != nil || address.Address != *guest.Email || len(*guest.Email) > 255 {
			return ErrGuestDetails
		}
	}
	for _, country := range []*string{guest.Nationality, guest.Country} {
		if country != nil && *country != "" && len(*country) != 2 {
			return ErrGuestDetails
		}
	}
	return nil
}

func lockPortalRates(ctx context.Context, propertyID int64, lines []BookingLine) error {
	ids := make([]int64, 0, len(lines))
	for _, line := range lines {
		ids = append(ids, line.RatePlanID)
	}
	locked, err := db.Select[int64](ctx, "select id from rate_plans where property_id = ? and id = any(?) order by id for share", propertyID, ids)
	if err == nil {
		slices.Sort(ids)
		if len(locked) != len(slices.Compact(ids)) {
			return ErrPlanUnavailable
		}
	}
	return err
}

func quotedBookingTotal(ctx context.Context, propertyID, groupID int64) (numeric.Decimal, error) {
	return db.SelectOne[numeric.Decimal](ctx, `select coalesce(sum(amount), 0.00) from (
		select n.amount from stay_nights n join stays s on s.id = n.stay_id
		where s.property_id = ? and s.stay_group_id = ?
		union all
		select a.unit_amount * a.quantity from stay_add_ons a join stays s on s.id = a.stay_id
		where s.property_id = ? and s.stay_group_id = ?
	) quoted`, propertyID, groupID, propertyID, groupID)
}
