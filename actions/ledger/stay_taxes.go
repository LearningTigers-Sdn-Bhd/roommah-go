package ledger

import (
	"context"
	"slices"

	"go.laravel.com/db"

	"app/models"
)

const (
	unitRevenueCode       = "unit_revenue"
	feeRevenueCode        = "fee_revenue"
	cancelFeeCode         = "cancellation_revenue"
	noShowFeeCode         = "no_show_revenue"
	earlyDepartureFeeCode = "early_departure_revenue"
)

// TaxesForStay returns the taxes on the stay's nights: those linked to unit revenue, without
// foreign-guest taxes for a domestic guest.
func TaxesForStay(ctx context.Context, prop *models.Property, stay models.Stay) ([]models.Tax, error) {
	key := unitRevenueCode
	if stay.IsDayUse() {
		key = models.DayUseRevenueKey
	}
	taxes, err := systemCodeTaxes(ctx, prop.ID, key)
	if err == nil {
		taxes, err = withoutWaivedTaxes(ctx, stay.ID, taxes)
	}
	return guestTaxes(ctx, prop, stay, taxes, err)
}

// TaxesForStayItem returns the taxes linked to a charge item's code (FEE for a free-text charge) for this guest.
func TaxesForStayItem(ctx context.Context, prop *models.Property, stay models.Stay, item *models.ChargeItem) ([]models.Tax, error) {
	taxes, err := ItemTaxes(ctx, prop.ID, item)
	return guestTaxes(ctx, prop, stay, taxes, err)
}

// CancellationFeeTaxes returns the taxes linked to cancellation revenue for this guest.
func CancellationFeeTaxes(ctx context.Context, prop *models.Property, stay models.Stay) ([]models.Tax, error) {
	taxes, err := systemCodeTaxes(ctx, prop.ID, cancelFeeCode)
	return guestTaxes(ctx, prop, stay, taxes, err)
}

// PolicyFeeTaxes returns the enabled non-collect-at-check-in taxes linked to a unit revenue policy code for this guest.
func PolicyFeeTaxes(ctx context.Context, prop *models.Property, stay models.Stay, systemKey string) ([]models.Tax, error) {
	taxes, err := systemCodeTaxes(ctx, prop.ID, systemKey)
	taxes, err = guestTaxes(ctx, prop, stay, taxes, err)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(taxes, func(t models.Tax) bool { return t.CollectAtCheckIn }), nil
}

func guestTaxes(ctx context.Context, prop *models.Property, stay models.Stay, taxes []models.Tax, err error) ([]models.Tax, error) {
	if err != nil || !slices.ContainsFunc(taxes, func(tax models.Tax) bool { return tax.ForeignGuestsOnly }) {
		return taxes, err
	}
	foreign, err := db.SelectOne[bool](ctx, `select h.foreign_guest from booking_holds h
		where h.property_id = ? and (h.stay_id = ? or exists(
			select 1 from booking_hold_units u
			where u.booking_hold_id = h.id and u.property_id = h.property_id and u.stay_id = ?))
	`, prop.ID, stay.ID, stay.ID)
	if db.IsNotFound(err) {
		return portalStayGuestTaxes(ctx, prop, stay, taxes)
	}
	if err != nil || foreign {
		return taxes, err
	}
	return slices.DeleteFunc(taxes, func(tax models.Tax) bool { return tax.ForeignGuestsOnly }), nil
}

func portalStayGuestTaxes(ctx context.Context, prop *models.Property, stay models.Stay, taxes []models.Tax) ([]models.Tax, error) {
	if stay.CreatedBy == nil {
		return taxes, nil
	}
	nationality, err := db.SelectOne[*string](ctx, `select g.nationality_code from guests g
		join users u on u.id = ? and u.is_company_user where g.property_id = ? and g.id = ?`,
		*stay.CreatedBy, prop.ID, stay.GuestID)
	if db.IsNotFound(err) {
		return taxes, nil
	}
	if err != nil {
		return nil, err
	}
	return portalGuestTaxes(prop, nationality, taxes), nil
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
