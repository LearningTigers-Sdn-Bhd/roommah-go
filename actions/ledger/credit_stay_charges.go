package ledger

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/access"
	"app/models"
)

func checkNewGroupCredit(ctx context.Context, prop *models.Property, actor *models.User, group models.StayGroup, reason *string) error {
	company, err := bookingCompany(ctx, prop.ID, group.CompanyID)
	if err != nil {
		return err
	}
	return checkGroupBookingCredit(ctx, prop, actor, group, company, creditCreateBooking, reason)
}

func checkGroupBookingCredit(ctx context.Context, prop *models.Property, actor *models.User, group models.StayGroup, company models.Company, action creditAction, reason *string) error {
	if company.CreditLimit == nil {
		return nil
	}
	stays, err := liveGroupStays(ctx, prop.ID, group.ID)
	if err != nil {
		return err
	}
	var total numeric.Decimal
	for _, stay := range stays {
		amount, err := unpostedStayCharges(ctx, prop, stay)
		if err != nil {
			return err
		}
		total = total.Add(amount)
	}
	return enforceCompanyCredit(ctx, prop, actor, company.ID, action, total, reason)
}

func unpostedStayCharges(ctx context.Context, prop *models.Property, stay models.Stay) (numeric.Decimal, error) {
	charges, err := projectedAgentCharges(ctx, prop.ID, stay.ID)
	if err != nil {
		return numeric.Decimal{}, err
	}
	taxesByItem := map[int64][]models.Tax{}
	var total numeric.Decimal
	for _, charge := range charges {
		var id int64
		if charge.ItemID != nil {
			id = *charge.ItemID
		}
		taxes, ok := taxesByItem[id]
		if !ok {
			taxes, err = creditChargeTaxes(ctx, prop, stay, id)
			if err != nil {
				return numeric.Decimal{}, err
			}
			taxesByItem[id] = taxes
		}
		amount, err := access.CalculateTaxes(charge.Amount, charge.Quantity, taxes)
		if err != nil {
			return numeric.Decimal{}, err
		}
		total = total.Add(amount.Gross)
	}
	return total.Round(2), nil
}

func creditChargeTaxes(ctx context.Context, prop *models.Property, stay models.Stay, itemID int64) ([]models.Tax, error) {
	if itemID == 0 {
		return TaxesForStay(ctx, prop, stay)
	}
	item, err := model.Query[models.ChargeItem]().WhereEq("property_id", prop.ID).WhereEq("id", itemID).First(ctx)
	if err != nil {
		return nil, err
	}
	return TaxesForStayItem(ctx, prop, stay, &item)
}
