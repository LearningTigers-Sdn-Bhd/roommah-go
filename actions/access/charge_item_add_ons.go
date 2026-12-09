package access

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

var ErrChargeChildPrice = errors.New("Choose a valid child price for each age group.")

type ChargeItemChildPrice struct {
	AgeGroupID int64                 `json:"age_group_id"`
	Pricing    models.AgeBandPricing `json:"pricing"`
	Value      *numeric.Decimal      `json:"value"`
}

func ChargeItemAddOnPrices(ctx context.Context, propertyID int64, item models.ChargeItem) ([]ChargeItemChildPrice, error) {
	if !guestChargeItem(item) {
		return nil, nil
	}
	return db.Select[ChargeItemChildPrice](ctx, `
		select g.id as age_group_id,
			coalesce(p.pricing, case when c.default_amount is null then 'free' else 'percent' end) as pricing,
			case when p.id is null and c.default_amount is not null then 100 else p.value end as value
		from property_age_groups g join charge_items c on c.property_id = g.property_id and c.id = ?
		left join charge_item_child_prices p on p.charge_item_id = c.id and p.age_group_id = g.id
		where g.property_id = ? and g.active order by g.min_age, g.id
	`, item.ID, propertyID)
}

func SaveChargeItemAddOnSettings(ctx context.Context, prop *models.Property, actor *models.User, id int64, autoAdd, channel bool, prices []ChargeItemChildPrice) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		item, err := db.SelectOne[models.ChargeItem](ctx, "select * from charge_items where property_id = ? and id = ? for update", prop.ID, id)
		if err != nil {
			return err
		}
		if autoAdd {
			if item.DefaultAmount == nil {
				return ErrAutoAddNeedsPrice
			}
			if err := checkTransportFareAutoAdd(ctx, prop.ID, id); err != nil {
				return err
			}
		}
		if prices != nil {
			if err := saveChargeItemChildPrices(ctx, prop.ID, item, prices); err != nil {
				return err
			}
		}
		item.AutoAdd, item.AutoAddChannels = autoAdd, autoAdd && channel
		if err := model.Save(ctx, &item); err != nil {
			return err
		}
		return core.LogActivity(ctx, &prop.ID, actor, "charge_item.add_on_settings_updated", "charge_item", item.ID, map[string]any{
			"auto_add": item.AutoAdd, "auto_add_channels": item.AutoAddChannels,
		})
	})
}

func saveChargeItemChildPrices(ctx context.Context, propertyID int64, item models.ChargeItem, prices []ChargeItemChildPrice) error {
	active, err := ChargeItemAddOnPrices(ctx, propertyID, item)
	if err != nil {
		return err
	}
	if len(active) != len(prices) {
		return ErrChargeChildPrice
	}
	pending := make(map[int64]bool, len(active))
	for _, row := range active {
		pending[row.AgeGroupID] = true
	}
	for _, row := range prices {
		if !pending[row.AgeGroupID] || !validChargeItemChildPrice(item, row) {
			return ErrChargeChildPrice
		}
		delete(pending, row.AgeGroupID)
		if _, err := db.Exec(ctx, `
			insert into charge_item_child_prices(charge_item_id, age_group_id, pricing, value) values (?, ?, ?, ?)
			on conflict (charge_item_id, age_group_id) do update set pricing = excluded.pricing, value = excluded.value
		`, item.ID, row.AgeGroupID, row.Pricing, row.Value); err != nil {
			return err
		}
	}
	return nil
}

func validChargeItemChildPrice(item models.ChargeItem, row ChargeItemChildPrice) bool {
	if row.Pricing == models.AgePriceFree {
		return row.Value == nil
	}
	if row.Value == nil || !row.Value.Equal(row.Value.Round(2)) || row.Value.Sign() < 0 {
		return false
	}
	if row.Pricing == models.AgePricePercent {
		return item.DefaultAmount != nil && row.Value.Sign() > 0 && row.Value.Cmp(numeric.FromInt(100)) <= 0
	}
	return row.Pricing == models.AgePriceFixed && row.Value.Cmp(numeric.FromInt(10000000000)) < 0
}

func guestChargeItem(item models.ChargeItem) bool {
	return item.ChargingUnit == models.ChargingPerGuest || item.ChargingUnit == models.ChargingPerGuestNight
}
