package access

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/db"

	"app/models"
)

var (
	ErrTransportFareName    = errors.New("Another fare already uses this name.")
	ErrTransportFareInUse   = errors.New("This fare is used by an available route or departure. Change their fare first.")
	ErrTransportFareAutoAdd = errors.New("This fare is attached to a route or departure and is charged through its trip.")
)

func CheckTransportFareUse(ctx context.Context, propertyID, itemID int64, activeOnly bool) (bool, error) {
	return db.SelectOne[bool](ctx, `select exists (
		select from transport_routes where property_id = ? and ? in (per_person_charge_item_id, private_charge_item_id)
			and (not ? or active)
		union all
		select from transport_departures where property_id = ? and charge_item_id = ? and (not ? or active)
	)`, propertyID, itemID, activeOnly, propertyID, itemID, activeOnly)
}

func checkTransportFareName(ctx context.Context, propertyID, itemID int64, name string) error {
	if _, err := db.Exec(ctx, "select pg_advisory_xact_lock(hashtextextended(?, ?))", "transport-fares", propertyID); err != nil {
		return err
	}
	found, err := db.SelectOne[bool](ctx, `select exists (select from charge_items i
		join transaction_codes c on c.id = i.transaction_code_id and c.property_id = i.property_id
		where i.property_id = ? and c.category = 'transport' and lower(i.name) = lower(?) and i.id <> ?)`,
		propertyID, strings.TrimSpace(name), itemID)
	if err != nil {
		return err
	}
	if found {
		return ErrTransportFareName
	}
	return nil
}

func checkTransportFareUpdate(ctx context.Context, code models.TransactionCode, item models.ChargeItem, input ChargeItemInput) error {
	if code.Category != models.CatTransport {
		return nil
	}
	if err := checkTransportFareName(ctx, item.PropertyID, item.ID, input.Name); err != nil {
		return err
	}
	if !input.Active {
		used, err := CheckTransportFareUse(ctx, item.PropertyID, item.ID, true)
		if err != nil {
			return err
		}
		if used {
			return ErrTransportFareInUse
		}
	}
	if input.AutoAdd {
		return checkTransportFareAutoAdd(ctx, item.PropertyID, item.ID)
	}
	return nil
}

func checkTransportFareAutoAdd(ctx context.Context, propertyID, itemID int64) error {
	used, err := CheckTransportFareUse(ctx, propertyID, itemID, false)
	if err != nil {
		return err
	}
	if used {
		return ErrTransportFareAutoAdd
	}
	return nil
}
