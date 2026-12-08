package ledger

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

func resolveStayAddOnRows(ctx context.Context, prop *models.Property, stay models.Stay, item models.ChargeItem, input StayAddOnInput, childAges ...int) ([]models.StayAddOn, error) {
	nightly := item.ChargingUnit == models.ChargingPerNight || item.ChargingUnit == models.ChargingPerGuestNight
	dates, err := stayAddOnDates(core.PropertyToday(ctx, prop.ID), stay, input.ServiceDate, nightly)
	if err != nil {
		return nil, err
	}
	if input.Quantity != nil && (*input.Quantity < 1 || *input.Quantity > 999) {
		return nil, ErrChargeQuantityInvalid
	}
	amount, err := stayAddOnAmount(item, input.UnitAmount)
	if err != nil {
		return nil, err
	}
	row := models.StayAddOn{StayID: stay.ID, ChargeItemID: item.ID, UnitAmount: amount, Quantity: 1, Nightly: nightly}
	rows := []models.StayAddOn{row}
	switch item.ChargingUnit {
	case models.ChargingPerItem:
		if input.Quantity != nil {
			rows[0].Quantity = *input.Quantity
		}
	case models.ChargingPerGuest, models.ChargingPerGuestNight:
		rows, err = splitAddOnByAge(ctx, prop.ID, stay, item, row, childAges)
		if err != nil {
			return nil, err
		}
	}
	result := make([]models.StayAddOn, 0, len(dates)*len(rows))
	for _, day := range dates {
		for _, line := range rows {
			line.ServiceDate = day
			result = append(result, line)
		}
	}
	return result, nil
}

func stayAddOnDates(today date.Date, stay models.Stay, serviceDate *date.Date, nightly bool) ([]*date.Date, error) {
	if stay.IsDayUse() {
		if nightly || (serviceDate != nil && *serviceDate != stay.ArrivalDate) {
			return nil, ErrAddOnDate
		}
		return []*date.Date{&stay.ArrivalDate}, nil
	}
	if nightly {
		var nights []*date.Date
		for d := core.MaxDate(today, stay.ArrivalDate); d.Before(stay.DepartureDate); d = d.AddDays(1) {
			nights = append(nights, new(d))
		}
		if len(nights) == 0 {
			return nil, ErrAddOnDate
		}
		return nights, nil
	}
	if serviceDate != nil && (serviceDate.Before(today) || serviceDate.Before(stay.ArrivalDate) || serviceDate.After(stay.DepartureDate)) {
		return nil, ErrAddOnDate
	}
	if serviceDate == nil && stay.Status == models.StayCheckedIn {
		serviceDate = &today
	}
	return []*date.Date{serviceDate}, nil
}

func stayAddOnAmount(item models.ChargeItem, amount *numeric.Decimal) (numeric.Decimal, error) {
	if amount == nil {
		amount = item.DefaultAmount
	}
	if amount == nil || amount.Sign() < 0 || !amount.Equal(amount.Round(2)) || amount.Cmp(numeric.FromInt(10000000000)) >= 0 {
		return numeric.Decimal{}, ErrAddOnAmount
	}
	if item.DefaultAmount != nil && !item.AllowOverride && !amount.Equal(*item.DefaultAmount) {
		return numeric.Decimal{}, ErrChargeOverrideNotAllowed
	}
	return amount.Round(2), nil
}

type addOnChildPrice struct {
	AgeGroupID int64
	MinAge     int
	MaxAge     int
	Pricing    models.AgeBandPricing
	Value      *numeric.Decimal
}

func splitAddOnByAge(ctx context.Context, propertyID int64, stay models.Stay, item models.ChargeItem, adult models.StayAddOn, ages []int) ([]models.StayAddOn, error) {
	adult.Quantity = stay.Adults + stay.Children
	rows := []models.StayAddOn{adult}
	if stay.Children == 0 {
		return rows, nil
	}
	prices, err := db.Select[addOnChildPrice](ctx, `
		select p.age_group_id, a.min_age, a.max_age, p.pricing, p.value
		from charge_item_child_prices p join property_age_groups a on a.id = p.age_group_id
		where a.property_id = ? and a.active and p.charge_item_id = ? order by a.min_age, a.id
	`, propertyID, item.ID)
	if err != nil || len(prices) == 0 {
		return rows, err
	}
	if ages == nil {
		ages, err = StayChildAges(ctx, propertyID, stay.ID)
		if err != nil {
			return nil, err
		}
	}
	for _, price := range prices {
		var qty int
		for _, age := range ages {
			if age >= price.MinAge && age <= price.MaxAge {
				qty++
			}
		}
		rows[0].Quantity -= qty
		if qty > 0 && price.Pricing != models.AgePriceFree {
			child := adult
			child.AgeGroupID, child.Quantity = &price.AgeGroupID, qty
			child.UnitAmount = addOnChildAmount(item.DefaultAmount, price)
			rows = append(rows, child)
		}
	}
	return rows, nil
}

func addOnChildAmount(base *numeric.Decimal, price addOnChildPrice) numeric.Decimal {
	if price.Pricing == models.AgePricePercent {
		if base == nil {
			return numeric.FromInt(0).Round(2)
		}
		return base.Mul(*price.Value).Div(numeric.FromInt(100), 2)
	}
	return price.Value.Round(2)
}
