package transport

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/actions/access"
	"app/models"
)

// Fare is a Transport charge item charged per guest or once per trip (per item).
type Fare struct {
	ID           int64               `json:"id"`
	Name         string              `json:"name"`
	Code         string              `json:"code"`
	ChargingUnit models.ChargingUnit `json:"charging_unit"`
	Amount       *numeric.Decimal    `json:"amount"`
	Active       bool                `json:"active"`
	AutoAdd      bool                `json:"auto_add"`
	UsedBy       int                 `json:"used_by"`
}

const fareSelect = `
	select i.id, i.name, c.code, i.charging_unit, i.default_amount amount, i.active, i.auto_add,
		(select count(*) from transport_routes r where r.property_id = i.property_id and r.active
			and i.id in (r.per_person_charge_item_id, r.private_charge_item_id))
		+ (select count(*) from transport_departures d where d.property_id = i.property_id and d.active and d.charge_item_id = i.id) used_by
	from charge_items i join transaction_codes c on c.id = i.transaction_code_id and c.property_id = i.property_id
	where i.property_id = ? and c.category = 'transport' and i.charging_unit in ('per_guest', 'per_item')`

// Fares lists every fare, available or not, in the charge item order.
func Fares(ctx context.Context, propertyID int64) ([]Fare, error) {
	return db.Select[Fare](ctx, fareSelect+" order by i.position, i.id", propertyID)
}

// FareOptions lists the fares a picker offers: available, a fixed price, never added automatically.
func FareOptions(ctx context.Context, propertyID int64) ([]Fare, error) {
	return db.Select[Fare](ctx, fareSelect+" and i.active and i.default_amount is not null and not i.auto_add order by i.position, i.id", propertyID)
}

func findFare(ctx context.Context, propertyID, id int64) (Fare, error) {
	fare, err := db.SelectOne[Fare](ctx, fareSelect+" and i.id = ?", propertyID, id)
	if db.IsNotFound(err) {
		return fare, ErrNotFound
	}
	return fare, err
}

type FareInput struct {
	Name     string          `json:"name"`
	Code     string          `json:"code"`
	PerGuest *bool           `json:"per_guest"`
	Price    numeric.Decimal `json:"price"`
	Active   *bool           `json:"active"`
}

func (in FareInput) unit(current models.ChargingUnit) models.ChargingUnit {
	if in.PerGuest == nil {
		return current
	}
	if *in.PerGuest {
		return models.ChargingPerGuest
	}
	return models.ChargingPerItem
}

func checkFareInput(input FareInput) error {
	if length := len([]rune(strings.TrimSpace(input.Name))); length == 0 || length > 120 {
		return refuse("name", "name", "Enter a fare name of at most 120 characters.")
	}
	if len([]rune(strings.TrimSpace(input.Code))) > 20 {
		return refuse("code", "code", "Enter a code of at most 20 characters.")
	}
	price := input.Price
	if price.Sign() <= 0 || !price.Equal(price.Round(2)) || price.Cmp(numeric.FromInt(10000000)) >= 0 {
		return refuse("price", "price", "Enter a price above 0 with up to two decimal places.")
	}
	return nil
}

// CreateFare adds a Transport charge item with a fixed price that is never added automatically.
func CreateFare(ctx context.Context, prop *models.Property, actor *models.User, input FareInput) (models.ChargeItem, error) {
	if err := checkFareInput(input); err != nil {
		return models.ChargeItem{}, err
	}
	if strings.TrimSpace(input.Code) == "" {
		return models.ChargeItem{}, refuse("code", "code", "Enter a fare code.")
	}
	price := input.Price.Round(2)
	item, err := access.CreateChargeItem(ctx, prop, actor, access.ChargeItemInput{
		Name: input.Name, Code: input.Code, Category: models.CatTransport, DefaultAmount: &price,
		ChargingUnit: input.unit(models.ChargingPerGuest), Active: true,
	})
	return item, fareWriteError(err)
}

// UpdateFare changes a fare. A fare used by an available route or departure stays available.
func UpdateFare(ctx context.Context, prop *models.Property, actor *models.User, id int64, input FareInput) (models.ChargeItem, error) {
	fare, err := findFare(ctx, prop.ID, id)
	if err != nil {
		return models.ChargeItem{}, err
	}
	if err := checkFareInput(input); err != nil {
		return models.ChargeItem{}, err
	}
	active := fare.Active
	if input.Active != nil {
		active = *input.Active
	}
	description, err := db.SelectOne[*string](ctx, "select description from charge_items where property_id = ? and id = ?", prop.ID, id)
	if err != nil {
		return models.ChargeItem{}, err
	}
	code := input.Code
	if code == "" {
		code = fare.Code
	}
	price := input.Price.Round(2)
	item, err := access.UpdateChargeItem(ctx, prop, actor, id, access.ChargeItemInput{
		Name: input.Name, Code: code, Category: models.CatTransport, Description: description,
		DefaultAmount: &price, ChargingUnit: input.unit(fare.ChargingUnit), Active: active,
	})
	return item, fareWriteError(err)
}

func fareWriteError(err error) error {
	switch {
	case errors.Is(err, access.ErrTransportFareName):
		return refuse("duplicate", "name", err.Error())
	case errors.Is(err, access.ErrTransportFareInUse):
		return refuse("fare_in_use", "active", err.Error())
	case errors.Is(err, access.ErrDuplicateCode):
		return refuse("code", "code", "Another charge already uses this code.")
	case errors.Is(err, access.ErrTransactionCodeFormat):
		return refuse("code", "code", err.Error())
	default:
		return err
	}
}

// fareFits reports whether an item is an available fare of the unit. The current item of a row always fits.
func fareFits(ctx context.Context, propertyID int64, itemID *int64, unit models.ChargingUnit, current *int64) (bool, error) {
	if itemID == nil || (current != nil && *current == *itemID) {
		return true, nil
	}
	return db.SelectOne[bool](ctx, `select exists (`+fareSelect+` and i.id = ? and i.charging_unit = ?
		and i.active and i.default_amount is not null and not i.auto_add)`, propertyID, *itemID, unit)
}
