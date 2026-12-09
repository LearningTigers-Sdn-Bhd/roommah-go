package transport

import (
	"context"

	"go.laravel.com/db"

	"app/actions/ledger"
	"app/models"
)

// PostedChargeWarning is the toast after a change that kept a posted charge on the folio.
const PostedChargeWarning = "The old charge is already posted. Reverse it on the folio if needed."

// syncLegCharge replaces the leg's unposted charge with the fare it takes now. Posted rows are kept as they are.
func syncLegCharge(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay, leg models.StayTransportLeg) (bool, error) {
	postedKept, err := removeUnpostedCharges(ctx, prop.ID, leg.ID)
	if err != nil {
		return false, err
	}
	itemID, err := fareFor(ctx, leg)
	if err != nil || itemID == nil {
		return postedKept, err
	}
	skip, err := db.SelectOne[bool](ctx, `select exists (select from rate_plan_inclusions where property_id = ? and rate_plan_id = ? and charge_item_id = ?)
		or exists (select from stay_add_ons a where a.stay_id = ? and a.charge_item_id = ?
			and not exists (select from stay_transport_leg_add_ons x where x.stay_add_on_id = a.id))`,
		prop.ID, stay.RatePlanID, *itemID, stay.ID, *itemID)
	if err != nil || skip {
		return postedKept, err
	}
	err = ledger.AddStayAddOnTx(ctx, prop, actor, stay, ledger.StayAddOnInput{ChargeItemID: *itemID}, func(addOnID int64) error {
		_, err := db.Exec(ctx, "insert into stay_transport_leg_add_ons (leg_id, stay_id, stay_add_on_id) values (?, ?, ?)", leg.ID, stay.ID, addOnID)
		return err
	})
	if ledger.IsStayAddOnError(err) {
		return postedKept, chargeRefusal(leg)
	}
	return postedKept, err
}

func chargeRefusal(leg models.StayTransportLeg) error {
	if leg.DepartureID != nil {
		return refuse("charge_not_found", "departure_id", "This boat's fare is not available. Turn it on or change the departure's fare.")
	}
	return refuse("charge_not_found", "route_id", "This route's price is not available. Turn it on or change the route's price.")
}

// removeUnpostedCharges deletes the leg's unposted add-on rows and reports whether a posted one stays.
func removeUnpostedCharges(ctx context.Context, propertyID, legID int64) (bool, error) {
	type linked struct {
		ID     int64
		Posted bool
	}
	rows, err := db.Select[linked](ctx, `select a.id, a.folio_line_id is not null posted from stay_add_ons a
		join stay_transport_leg_add_ons x on x.stay_add_on_id = a.id
		join stay_transport_legs l on l.id = x.leg_id where l.property_id = ? and l.id = ?`, propertyID, legID)
	if err != nil {
		return false, err
	}
	posted, unposted := false, []int64{}
	for _, row := range rows {
		if row.Posted {
			posted = true
		} else {
			unposted = append(unposted, row.ID)
		}
	}
	if len(unposted) > 0 {
		if _, err := db.Exec(ctx, "delete from stay_add_ons where id = any(?) and folio_line_id is null", unposted); err != nil {
			return posted, err
		}
	}
	return posted, nil
}

// fareFor is the charge item a leg adds: the departure's fare or the route's fare of its type. Included and own add nothing.
func fareFor(ctx context.Context, leg models.StayTransportLeg) (*int64, error) {
	switch {
	case leg.ChargeType == models.ChargeIncluded || leg.ChargeType == models.ChargeOwn:
		return nil, nil
	case leg.DepartureID != nil:
		return db.SelectOne[*int64](ctx, `select coalesce(d.charge_item_id, r.per_person_charge_item_id) from transport_departures d
			join transport_routes r on r.id = d.route_id where d.property_id = ? and d.id = ?`, leg.PropertyID, *leg.DepartureID)
	case leg.RouteID == nil:
		return nil, nil
	case leg.ChargeType == models.ChargePrivate:
		return db.SelectOne[*int64](ctx, "select private_charge_item_id from transport_routes where property_id = ? and id = ?", leg.PropertyID, *leg.RouteID)
	default:
		return db.SelectOne[*int64](ctx, "select per_person_charge_item_id from transport_routes where property_id = ? and id = ?", leg.PropertyID, *leg.RouteID)
	}
}

// ChangeStayParty changes a stay's party and rewrites the unposted per person fares in the same transaction.
func ChangeStayParty(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, adults int, childAges []int) (models.Stay, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Stay, error) {
		stay, err := ledger.ChangeStayParty(ctx, prop, actor, stayID, adults, childAges)
		if err != nil {
			return stay, err
		}
		return stay, resyncLegCharges(ctx, prop, actor, stay)
	})
}

// resyncLegCharges writes the per person charges of a stay again. A leg whose charge is already posted is left alone.
func resyncLegCharges(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay) error {
	legs, err := db.Select[models.StayTransportLeg](ctx, `select l.* from stay_transport_legs l where l.property_id = ? and l.stay_id = ? and l.charge_type = 'per_person'
		and not exists (select from stay_transport_leg_add_ons x join stay_add_ons a on a.id = x.stay_add_on_id
			where x.leg_id = l.id and a.folio_line_id is not null) order by l.id`, prop.ID, stay.ID)
	if err != nil {
		return err
	}
	for _, leg := range legs {
		if _, err := syncLegCharge(ctx, prop, actor, stay, leg); err != nil {
			return err
		}
	}
	return nil
}
