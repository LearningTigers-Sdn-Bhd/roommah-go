package booking

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/access"
	"app/actions/inventory"
	"app/actions/ledger"
	"app/models"
)

var (
	ErrBookingDates = inventory.ErrOnlineStayDates
	ErrBookingParty = inventory.ErrOnlineStayParty
	ErrBookingPlan  = errors.New("This rate is not available online. Search again for an available rate.")
)

type BookingSearch struct {
	Arrival     date.Date
	Departure   date.Date
	Adults      int
	Children    int
	ChildAges   []int
	Nationality string
}

type BookingQuote struct {
	Cancellation        *BookingPolicy `json:"cancellation_policy,omitempty"`
	nightPrices         inventory.StayQuote
	UnitTypeID          int64            `json:"unit_type_id"`
	RatePlanID          int64            `json:"rate_plan_id"`
	UnitType            string           `json:"unit_type"`
	RatePlan            string           `json:"rate_plan"`
	Currency            string           `json:"currency"`
	Subtotal            numeric.Decimal  `json:"subtotal"`
	Total               numeric.Decimal  `json:"total"`
	Deposit             numeric.Decimal  `json:"due_now"`
	SecurityDeposit     *numeric.Decimal `json:"security_deposit,omitempty"`
	AtProperty          numeric.Decimal  `json:"tax_at_property"`
	Digest              string           `json:"quote_version"`
	CancellationDays    int              `json:"cancellation_days"`
	CancellationPercent numeric.Decimal  `json:"cancellation_percent"`
	Lines               []BookingQuote   `json:"lines,omitempty"`
}

func bookingDigest(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func bookingToday(ctx context.Context, propertyID int64) date.Date {
	tz := "Asia/Kuala_Lumpur"
	if setting, err := model.Query[models.PropertySetting]().WhereEq("property_id", propertyID).First(ctx); err == nil && setting.TimeZone != "" {
		tz = setting.TimeZone
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.UTC
	}
	return date.Of(date.Now(ctx).In(loc))
}

func ValidateBookingSearch(ctx context.Context, prop *models.Property, search BookingSearch) error {
	return inventory.ValidateOnlineStay(bookingToday(ctx, prop.ID), search.Arrival, search.Departure, search.Adults, search.Children)
}

func QuoteBooking(ctx context.Context, prop *models.Property, settings models.BookingWebsiteSetting, search BookingSearch, unitTypeID, planID int64) (BookingQuote, error) {
	if err := ValidateBookingSearch(ctx, prop, search); err != nil {
		return BookingQuote{}, err
	}
	kind, err := model.Query[models.UnitType]().WhereEq("property_id", prop.ID).WhereEq("id", unitTypeID).WhereNull("archived_at").First(ctx)
	if db.IsNotFound(err) {
		return BookingQuote{}, ErrBookingPlan
	}
	if err != nil {
		return BookingQuote{}, err
	}
	free, err := inventory.FreeUnits(ctx, prop.ID, kind.ID, search.Arrival, search.Departure)
	if err != nil {
		return BookingQuote{}, err
	}
	if len(free) == 0 {
		return BookingQuote{}, inventory.ErrNoAvailability
	}
	return priceBooking(ctx, prop, settings, search, kind, planID)
}

func priceBooking(ctx context.Context, prop *models.Property, settings models.BookingWebsiteSetting, search BookingSearch, kind models.UnitType, planID int64) (BookingQuote, error) {
	if search.Adults > kind.MaxAdults || search.Children > kind.MaxChildren {
		return BookingQuote{}, ErrBookingParty
	}
	plan, err := ledger.FindActiveRatePlan(ctx, prop.ID, kind.ID, planID)
	if errors.Is(err, inventory.ErrRatePlanMismatch) || (err == nil && (!plan.BookableOnline || plan.CompanyAccess != models.RatePlanEveryone || plan.IsDayPackage())) {
		return BookingQuote{}, ErrBookingPlan
	}
	if err != nil {
		return BookingQuote{}, err
	}
	if err := ledger.CheckStayRestrictions(ctx, planID, kind.ID, ledger.CreateStayInput{
		ArrivalDate: search.Arrival, DepartureDate: search.Departure,
	}); err != nil {
		return BookingQuote{}, err
	}
	price, err := inventory.QuoteStay(ctx, plan, kind, search.Arrival, search.Departure, search.Adults, search.Children, search.ChildAges...)
	if err != nil {
		return BookingQuote{}, err
	}
	total, atProperty, err := calculateBookingTaxes(ctx, prop, search.Nationality, price)
	if err != nil {
		return BookingQuote{}, err
	}
	if settings.ConciergeSecurityDeposit != nil {
		total, atProperty = total.Add(atProperty), numeric.FromInt(0).Round(2)
	}
	out := BookingQuote{
		UnitTypeID: kind.ID, RatePlanID: plan.ID, UnitType: kind.Name, RatePlan: plan.Name, Currency: prop.Currency,
		Subtotal: price.Total, Total: total, AtProperty: atProperty, nightPrices: price,
		CancellationDays: settings.CancellationDays, CancellationPercent: settings.CancellationPercent,
		Deposit: bookingDepositAmount(total, settings.DepositPercent),
	}
	if deposit := settings.ConciergeSecurityDeposit; deposit != nil && deposit.Sign() > 0 && total.Sign() > 0 {
		out.SecurityDeposit = deposit
		out.Deposit = out.Deposit.Add(*deposit).Round(2)
	}
	out.Digest = bookingDigest(fmt.Sprintf("%s|%s|%s|%s|%d|%s|%s",
		out.Subtotal, out.Total, out.Deposit, out.AtProperty, settings.CancellationDays, settings.CancellationPercent, settings.PaymentMode))
	policy, err := CurrentBookingPolicy(ctx, prop.ID)
	if err != nil {
		return BookingQuote{}, err
	}
	if policy != nil {
		out.Digest = bookingDigest(fmt.Sprintf("%s:%d", out.Digest, policy.ID))
		out.Cancellation = policy
	}
	return out, nil
}

func bookingDepositAmount(total, percent numeric.Decimal) numeric.Decimal {
	if total.Sign() <= 0 || percent.Sign() <= 0 {
		return numeric.FromInt(0).Round(2)
	}
	hundred := numeric.FromInt(100)
	product := total.Mul(percent)
	deposit := product.Div(hundred, 2)
	if deposit.Mul(hundred).Cmp(product) < 0 {
		deposit = deposit.Add(numeric.MustParse("0.01"))
	}
	return deposit
}

func calculateBookingTaxes(ctx context.Context, prop *models.Property, nationality string, price inventory.StayQuote) (numeric.Decimal, numeric.Decimal, error) {
	rows, err := ledger.UnitRevenueTaxes(ctx, prop.ID)
	if err != nil {
		return numeric.Decimal{}, numeric.Decimal{}, err
	}
	taxes := bookingTaxesForNationality(rows, nationality, prop.CountryCode)
	atCheckIn := make(map[int64]bool)
	for _, tax := range taxes {
		atCheckIn[tax.ID] = tax.CollectAtCheckIn
	}
	total, atProperty := numeric.FromInt(0), numeric.FromInt(0)
	for _, night := range price.Nights {
		tax, err := access.CalculateTaxes(night.Amount, 1, taxes)
		if err != nil {
			return numeric.Decimal{}, numeric.Decimal{}, err
		}
		total = total.Add(tax.Gross)
		for _, component := range tax.Taxes {
			if atCheckIn[component.TaxID] {
				total = total.Sub(component.Amount)
				atProperty = atProperty.Add(component.Amount)
			}
		}
	}
	return total.Round(2), atProperty.Round(2), nil
}

func SearchBookingOffers(ctx context.Context, prop *models.Property, settings models.BookingWebsiteSetting, search BookingSearch) ([]BookingQuote, error) {
	if err := ValidateBookingSearch(ctx, prop, search); err != nil {
		return nil, err
	}
	plans, err := db.Select[bookingRateChoice](ctx, `
		select rp.id as rate_plan_id, rt.unit_type_id
		from rate_plans rp join rate_plan_unit_types rt on rt.rate_plan_id = rp.id
		join unit_types ut on ut.id = rt.unit_type_id and ut.property_id = rp.property_id
		where rp.property_id = ? and rp.active and rp.archived_at is null
			and rp.bookable_online and rp.company_access = 'everyone' and ut.archived_at is null
			and not (rp.pricing_basis = 'package' and coalesce(rp.fixed_nights, 0) = 0)
		order by ut.position, rp.position, rp.id, ut.id
	`, prop.ID)
	if err != nil {
		return nil, err
	}
	offers := make([]BookingQuote, 0, len(plans))
	for _, plan := range plans {
		quote, err := QuoteBooking(ctx, prop, settings, search, plan.UnitTypeID, plan.RatePlanID)
		if IsBookingOfferUnavailable(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		offers = append(offers, quote)
	}
	return offers, nil
}

type bookingRateChoice struct {
	UnitTypeID int64
	RatePlanID int64
}

func IsBookingOfferUnavailable(err error) bool {
	return errors.Is(err, ErrBookingParty) || errors.Is(err, ErrBookingPlan) ||
		errors.Is(err, inventory.ErrRestrictionBlocked) || errors.Is(err, inventory.ErrNoAvailability) ||
		errors.Is(err, inventory.ErrRateMissing) || errors.Is(err, access.ErrInclusiveTaxExceedsAmount) ||
		errors.Is(err, inventory.ErrStayLengthMismatch) || errors.Is(err, inventory.ErrPackagePriceMissing) ||
		errors.Is(err, inventory.ErrPackageBelowInclusions) || errors.Is(err, inventory.ErrRateBelowInclusions)
}
