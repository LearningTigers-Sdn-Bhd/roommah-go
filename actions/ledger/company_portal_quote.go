package ledger

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/inventory"
	"app/models"
)

func QuotePortalUnit(ctx context.Context, prop *models.Property, unit models.UnitType, input CreateStayInput) (numeric.Decimal, error) {
	var total numeric.Decimal
	plan, err := FindActiveRatePlan(ctx, prop.ID, unit.ID, input.RatePlanID)
	if err != nil {
		return total, err
	}
	if err := CheckStayRestrictions(ctx, plan.ID, unit.ID, input); err != nil {
		return total, err
	}
	quote, err := inventory.QuoteStay(ctx, plan, unit, input.ArrivalDate, input.DepartureDate, input.Adults, len(input.ChildAges), input.ChildAges...)
	if err != nil {
		return total, err
	}
	extras, err := quotePortalAddOns(ctx, prop, input)
	return quote.Total.Add(extras).Round(2), err
}

func quotePortalAddOns(ctx context.Context, prop *models.Property, input CreateStayInput) (numeric.Decimal, error) {
	var total numeric.Decimal
	items, err := model.Query[models.ChargeItem]().WhereEq("property_id", prop.ID).
		WhereEq("active", true).WhereEq("auto_add", true).Get(ctx)
	if err != nil {
		return total, err
	}
	stay := models.Stay{Adults: input.Adults, Children: len(input.ChildAges), ArrivalDate: input.ArrivalDate, DepartureDate: input.DepartureDate}
	for _, item := range items {
		rows, err := resolveStayAddOnRows(ctx, prop, stay, item, StayAddOnInput{ChargeItemID: item.ID}, input.ChildAges...)
		if err != nil {
			return total, err
		}
		for _, row := range rows {
			total = total.Add(row.UnitAmount.Mul(numeric.FromInt(int64(row.Quantity))))
		}
	}
	return total, nil
}

func portalGuestTaxes(prop *models.Property, nationality *string, taxes []models.Tax) []models.Tax {
	if nationality != nil && strings.EqualFold(*nationality, prop.CountryCode) {
		return slices.DeleteFunc(taxes, func(tax models.Tax) bool { return tax.ForeignGuestsOnly })
	}
	return taxes
}

func routePortalAddOns(ctx context.Context, prop *models.Property, actor *models.User, group models.StayGroup) error {
	master, err := model.Query[models.Folio]().WhereEq("property_id", prop.ID).WhereEq("master_stay_group_id", group.ID).First(ctx)
	if err != nil {
		return err
	}
	codes, err := db.Select[int64](ctx, `select distinct i.transaction_code_id from stay_add_ons a
		join stays s on s.id = a.stay_id join charge_items i on i.property_id = s.property_id and i.id = a.charge_item_id
		where s.property_id = ? and s.stay_group_id = ? and i.auto_add order by i.transaction_code_id`, prop.ID, group.ID)
	if err != nil {
		return err
	}
	for _, code := range codes {
		if err := CreateRoutingRule(ctx, prop, actor, group.ID, RoutingRuleInput{TransactionCodeID: &code, TargetFolioID: master.ID}); err != nil {
			return err
		}
	}
	return nil
}
