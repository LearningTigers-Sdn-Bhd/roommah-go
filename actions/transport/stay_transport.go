package transport

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type StayLegSlot struct {
	Mode        models.TransportMode      `json:"mode"`
	Direction   models.TransportDirection `json:"direction"`
	Label       string                    `json:"label"`
	Date        string                    `json:"date"`
	Editable    bool                      `json:"editable"`
	Leg         *models.StayTransportLeg  `json:"leg"`
	RouteName   *string                   `json:"route_name"`
	ChargeTypes []models.EnumOption       `json:"charge_types"`
	Assigned    *Sailing                  `json:"assigned"`
	Departures  []Sailing                 `json:"departures"`
}

type stayLegWithRoute struct {
	models.StayTransportLeg
	RouteName *string
}

func StayTransport(ctx context.Context, prop *models.Property, stay models.Stay, canEdit bool) ([]StayLegSlot, error) {
	modes, err := Modes(ctx, prop)
	if err != nil {
		return nil, err
	}
	legs, err := db.Select[stayLegWithRoute](ctx, `select l.*, r.name route_name from stay_transport_legs l
		left join transport_departures d on d.property_id = l.property_id and d.id = l.departure_id
		left join transport_routes r on r.property_id = l.property_id and r.id = coalesce(l.route_id, d.route_id)
		where l.property_id = ? and l.stay_id = ?`, prop.ID, stay.ID)
	if err != nil {
		return nil, err
	}
	slots := []StayLegSlot{}
	for _, mode := range modes {
		if mode == models.TransportBoat && stay.IsDayUse() {
			continue
		}
		for _, dir := range []models.TransportDirection{models.DirectionIn, models.DirectionOut} {
			slot, err := stayLegSlot(ctx, prop, stay, mode, dir, legs, canEdit)
			if err != nil {
				return nil, err
			}
			slots = append(slots, slot)
		}
	}
	return slots, nil
}

func stayLegSlot(ctx context.Context, prop *models.Property, stay models.Stay, mode models.TransportMode, dir models.TransportDirection, legs []stayLegWithRoute, canEdit bool) (StayLegSlot, error) {
	day := legDate(stay, dir)
	slot := StayLegSlot{Mode: mode, Direction: dir, Label: dir.Label(mode), Date: day.String(),
		Editable: canEdit && legStayOpen(stay, dir), ChargeTypes: mode.ChargeTypeOptions(), Departures: []Sailing{}}
	for i := range legs {
		if legs[i].Mode == mode && legs[i].Direction == dir {
			slot.Leg, slot.RouteName = &legs[i].StayTransportLeg, legs[i].RouteName
			break
		}
	}
	if mode != models.TransportBoat {
		return slot, nil
	}
	sailings, err := Sailings(ctx, prop.ID, day)
	if err != nil {
		return slot, err
	}
	for i := range sailings {
		sailing := &sailings[i]
		if slot.Leg != nil && slot.Leg.DepartureID != nil && sailing.Direction == dir {
			if slot.Leg.RunID != nil && sameID(slot.Leg.RunID, sailing.RunID) {
				slot.Assigned = sailing
			} else if slot.Assigned == nil && sailing.Main && sameID(slot.Leg.DepartureID, sailing.DepartureID) {
				slot.Assigned = sailing
			}
		}
		if sailing.Direction == dir && sailing.DepartureID != nil && sailing.Main && !sailing.RouteArchived &&
			(!sailing.Cancelled || (slot.Leg != nil && sameID(slot.Leg.DepartureID, sailing.DepartureID))) {
			slot.Departures = append(slot.Departures, *sailing)
		}
	}
	return slot, nil
}

func FindStay(ctx context.Context, propertyID, stayID int64) (models.Stay, error) {
	stay, err := model.Query[models.Stay]().WhereEq("property_id", propertyID).WhereEq("id", stayID).First(ctx)
	if db.IsNotFound(err) {
		return stay, ErrNotFound
	}
	return stay, err
}
