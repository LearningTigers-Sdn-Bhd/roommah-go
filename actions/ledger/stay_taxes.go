package ledger

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/db"

	"app/models"
)

var ErrNationalityRequired = errors.New("Set the guest's nationality before check-in or posting charges when a foreign-only tax is enabled.")

const (
	unitRevenueCode       = "unit_revenue"
	feeRevenueCode        = "fee_revenue"
	cancelFeeCode         = "cancellation_revenue"
	noShowFeeCode         = "no_show_revenue"
	earlyDepartureFeeCode = "early_departure_revenue"
)

// IsForeignNationality reports whether a nationality code is set and differs from the property's country code.
func IsForeignNationality(code *string, propertyCountry string) bool {
	if code == nil {
		return false
	}
	c := strings.ToUpper(strings.TrimSpace(*code))
	if c == "" {
		return false
	}
	prop := strings.ToUpper(strings.TrimSpace(propertyCountry))
	if prop == "" {
		prop = "MY"
	}
	return c != prop
}

// StayNationalityCode returns the primary guest's nationality code, falling back to stays.guest_id.
func StayNationalityCode(ctx context.Context, propertyID int64, stay models.Stay) (*string, error) {
	code, err := db.SelectOne[*string](ctx, `
		select g.nationality_code from guests g
		where g.property_id = ? and g.id = coalesce(
			(select sg.guest_id from stay_guests sg where sg.stay_id = ? and sg.is_primary order by sg.id asc limit 1),
			?
		)
	`, propertyID, stay.ID, stay.GuestID)
	if db.IsNotFound(err) {
		return nil, nil
	}
	return code, err
}

// HasEnabledForeignOnlyTax reports whether the property has at least one enabled foreign-guests-only tax.
func HasEnabledForeignOnlyTax(ctx context.Context, propertyID int64) (bool, error) {
	return db.SelectOne[bool](ctx, "select exists(select 1 from taxes where property_id = ? and enabled and foreign_guests_only)", propertyID)
}

// TaxesForStay returns the taxes on the stay's nights: those linked to unit revenue, without
// foreign-guest taxes for a domestic or unknown-nationality guest.
func TaxesForStay(ctx context.Context, prop *models.Property, stay models.Stay) ([]models.Tax, error) {
	taxes, err := rawStayTaxes(ctx, prop, stay)
	return guestTaxes(ctx, prop, stay, taxes, err, false)
}

// PostingTaxesForStay returns the taxes for posting a stay night or day-use block, refusing when a
// foreign-only tax applies and the guest has no known nationality or booking hold.
func PostingTaxesForStay(ctx context.Context, prop *models.Property, stay models.Stay) ([]models.Tax, error) {
	taxes, err := rawStayTaxes(ctx, prop, stay)
	return guestTaxes(ctx, prop, stay, taxes, err, true)
}

func rawStayTaxes(ctx context.Context, prop *models.Property, stay models.Stay) ([]models.Tax, error) {
	key := unitRevenueCode
	if stay.IsDayUse() {
		key = models.DayUseRevenueKey
	}
	taxes, err := systemCodeTaxes(ctx, prop.ID, key)
	if err == nil {
		taxes, err = withoutWaivedTaxes(ctx, stay.ID, taxes)
	}
	return taxes, err
}

// TaxesForStayItem returns the taxes linked to a charge item's code (FEE for a free-text charge) for this guest.
func TaxesForStayItem(ctx context.Context, prop *models.Property, stay models.Stay, item *models.ChargeItem) ([]models.Tax, error) {
	taxes, err := ItemTaxes(ctx, prop.ID, item)
	return guestTaxes(ctx, prop, stay, taxes, err, false)
}

// PostingTaxesForStayItem returns item taxes for ledger posting, refusing unknown nationality on foreign-only taxes.
func PostingTaxesForStayItem(ctx context.Context, prop *models.Property, stay models.Stay, item *models.ChargeItem) ([]models.Tax, error) {
	taxes, err := ItemTaxes(ctx, prop.ID, item)
	return guestTaxes(ctx, prop, stay, taxes, err, true)
}

// CancellationFeeTaxes returns the taxes linked to cancellation revenue for this guest.
func CancellationFeeTaxes(ctx context.Context, prop *models.Property, stay models.Stay) ([]models.Tax, error) {
	taxes, err := systemCodeTaxes(ctx, prop.ID, cancelFeeCode)
	return guestTaxes(ctx, prop, stay, taxes, err, false)
}

// PolicyFeeTaxes returns the enabled non-collect-at-check-in taxes linked to a unit revenue policy code for this guest.
func PolicyFeeTaxes(ctx context.Context, prop *models.Property, stay models.Stay, systemKey string) ([]models.Tax, error) {
	taxes, err := systemCodeTaxes(ctx, prop.ID, systemKey)
	if err != nil {
		return nil, err
	}
	taxes = slices.DeleteFunc(taxes, func(t models.Tax) bool { return t.CollectAtCheckIn })
	return guestTaxes(ctx, prop, stay, taxes, nil, true)
}

func guestTaxes(ctx context.Context, prop *models.Property, stay models.Stay, taxes []models.Tax, err error, requireKnown bool) ([]models.Tax, error) {
	if err != nil || !slices.ContainsFunc(taxes, func(tax models.Tax) bool { return tax.ForeignGuestsOnly }) {
		return taxes, err
	}
	if foreign, ok, holdErr := stayBookingHoldForeign(ctx, prop.ID, stay.ID); holdErr != nil {
		return nil, holdErr
	} else if ok {
		if foreign {
			return taxes, nil
		}
		return stripForeignTaxes(taxes), nil
	}
	nationality, err := StayNationalityCode(ctx, prop.ID, stay)
	if err != nil {
		return nil, err
	}
	if nationality == nil || strings.TrimSpace(*nationality) == "" {
		if requireKnown {
			return nil, ErrNationalityRequired
		}
		return stripForeignTaxes(taxes), nil
	}
	if IsForeignNationality(nationality, prop.CountryCode) {
		return taxes, nil
	}
	return stripForeignTaxes(taxes), nil
}

func waivableGuestTaxes(ctx context.Context, prop *models.Property, stay models.Stay, taxes []models.Tax) ([]models.Tax, error) {
	if !slices.ContainsFunc(taxes, func(tax models.Tax) bool { return tax.ForeignGuestsOnly }) {
		return taxes, nil
	}
	if foreign, ok, err := stayBookingHoldForeign(ctx, prop.ID, stay.ID); err != nil {
		return nil, err
	} else if ok {
		if foreign {
			return taxes, nil
		}
		return stripForeignTaxes(taxes), nil
	}
	nationality, err := StayNationalityCode(ctx, prop.ID, stay)
	if err != nil {
		return nil, err
	}
	if nationality == nil || strings.TrimSpace(*nationality) == "" || IsForeignNationality(nationality, prop.CountryCode) {
		return taxes, nil
	}
	return stripForeignTaxes(taxes), nil
}

func requireCheckInNationalityTx(ctx context.Context, prop *models.Property, stay models.Stay) error {
	if stay.IsDayUse() {
		taxes, err := rawStayTaxes(ctx, prop, stay)
		if err != nil || !slices.ContainsFunc(taxes, func(tax models.Tax) bool { return tax.ForeignGuestsOnly }) {
			return err
		}
	} else {
		hasForeignTax, err := HasEnabledForeignOnlyTax(ctx, prop.ID)
		if err != nil || !hasForeignTax {
			return err
		}
	}
	if _, hasHold, err := stayBookingHoldForeign(ctx, prop.ID, stay.ID); err != nil || hasHold {
		return err
	}
	nationality, err := StayNationalityCode(ctx, prop.ID, stay)
	if err != nil {
		return err
	}
	if nationality == nil || strings.TrimSpace(*nationality) == "" {
		return ErrNationalityRequired
	}
	return nil
}

func checkedOutGuestTaxWarningTx(ctx context.Context, prop *models.Property, stay models.Stay, prevPrimaryID, nextPrimaryID int64) (string, error) {
	if stay.Status != models.StayCheckedOut || prevPrimaryID == nextPrimaryID || prevPrimaryID == 0 {
		return "", nil
	}
	prevNat, err := guestNationalityByID(ctx, prop.ID, prevPrimaryID)
	if err != nil {
		return "", err
	}
	nextNat, err := guestNationalityByID(ctx, prop.ID, nextPrimaryID)
	if err != nil {
		return "", err
	}
	if isBlankOpt(prevNat) || isBlankOpt(nextNat) ||
		IsForeignNationality(prevNat, prop.CountryCode) == IsForeignNationality(nextNat, prop.CountryCode) {
		return "", nil
	}
	names, err := db.Select[string](ctx, "select name from taxes where property_id = ? and enabled and foreign_guests_only order by name", prop.ID)
	if err != nil || len(names) == 0 {
		return "", err
	}
	return fmt.Sprintf("Guest updated. %s was charged on the previous guest's nationality (%s). If it is different for this guest, correct it on the folio.",
		joinTaxNames(names), strings.ToUpper(strings.TrimSpace(*prevNat))), nil
}

func stayBookingHoldForeign(ctx context.Context, propertyID, stayID int64) (bool, bool, error) {
	foreign, err := db.SelectOne[bool](ctx, `select h.foreign_guest from booking_holds h
		where h.property_id = ? and (h.stay_id = ? or exists(
			select 1 from booking_hold_units u
			where u.booking_hold_id = h.id and u.property_id = h.property_id and u.stay_id = ?))
	`, propertyID, stayID, stayID)
	if db.IsNotFound(err) {
		return false, false, nil
	}
	if err != nil {
		return false, false, err
	}
	return foreign, true, nil
}

func guestNationalityByID(ctx context.Context, propertyID, guestID int64) (*string, error) {
	nat, err := db.SelectOne[*string](ctx, "select nationality_code from guests where property_id = ? and id = ?", propertyID, guestID)
	if db.IsNotFound(err) {
		return nil, nil
	}
	return nat, err
}

func stripForeignTaxes(taxes []models.Tax) []models.Tax {
	return slices.DeleteFunc(taxes, func(tax models.Tax) bool { return tax.ForeignGuestsOnly })
}

func isBlankOpt(s *string) bool {
	return s == nil || strings.TrimSpace(*s) == ""
}

func joinTaxNames(names []string) string {
	switch len(names) {
	case 0:
		return ""
	case 1:
		return names[0]
	default:
		return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
	}
}

// UnitRevenueTaxes returns the enabled taxes linked to unit revenue (nightly charges).
func UnitRevenueTaxes(ctx context.Context, propertyID int64) ([]models.Tax, error) {
	return systemCodeTaxes(ctx, propertyID, unitRevenueCode)
}

// ItemTaxes returns the enabled taxes linked to a charge item's code. A free-text charge uses the FEE code.
func ItemTaxes(ctx context.Context, propertyID int64, item *models.ChargeItem) ([]models.Tax, error) {
	if item == nil {
		return systemCodeTaxes(ctx, propertyID, feeRevenueCode)
	}
	return CodeTaxes(ctx, propertyID, item.TransactionCodeID)
}

// CodeTaxes returns the enabled taxes linked to one transaction code.
func CodeTaxes(ctx context.Context, propertyID, codeID int64) ([]models.Tax, error) {
	return db.Select[models.Tax](ctx, `select t.* from taxes t join tax_transaction_codes l on l.tax_id = t.id
		where t.property_id = ? and t.enabled and l.transaction_code_id = ? order by t.id`, propertyID, codeID)
}

func systemCodeTaxes(ctx context.Context, propertyID int64, key string) ([]models.Tax, error) {
	return db.Select[models.Tax](ctx, `select t.* from taxes t join tax_transaction_codes l on l.tax_id = t.id
		join transaction_codes c on c.id = l.transaction_code_id and c.property_id = t.property_id
		where t.property_id = ? and t.enabled and c.system_key = ? order by t.id`, propertyID, key)
}
