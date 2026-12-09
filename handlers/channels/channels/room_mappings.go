package channels

import (
	"context"

	"go.laravel.com/db"
)

type roomMapping struct {
	UnitTypeID int64         `json:"-"`
	Name       string        `json:"name"`
	ExternalID string        `json:"externalId"`
	Rates      []rateMapping `db:"-" json:"rates"`
}

type rateMapping struct {
	ID         int64  `json:"id"`
	UnitTypeID int64  `json:"-"`
	Name       string `json:"name"`
	ExternalID string `json:"externalId"`
}

func channexRoomMappings(ctx context.Context, propertyID, channelPropertyID int64) ([]roomMapping, error) {
	rooms, err := db.Select[roomMapping](ctx, `
		select m.unit_type_id, u.name, m.external_room_type_id as external_id
		from channel_unit_type_mappings m
		join unit_types u on u.id = m.unit_type_id and u.property_id = m.property_id
		where m.property_id = ? and m.channel_property_id = ?
		order by u.name, m.id
	`, propertyID, channelPropertyID)
	if err != nil {
		return nil, err
	}
	rates, err := db.Select[rateMapping](ctx, `
		select m.id, m.unit_type_id, r.name, m.external_rate_plan_id as external_id
		from channel_rate_plan_mappings m
		join rate_plans r on r.id = m.rate_plan_id and r.property_id = m.property_id
		where m.property_id = ? and m.channel_property_id = ?
		order by r.name, m.id
	`, propertyID, channelPropertyID)
	if err != nil {
		return nil, err
	}
	byRoom := make(map[int64][]rateMapping)
	for _, rate := range rates {
		byRoom[rate.UnitTypeID] = append(byRoom[rate.UnitTypeID], rate)
	}
	for i := range rooms {
		rooms[i].Rates = append([]rateMapping{}, byRoom[rooms[i].UnitTypeID]...)
	}
	return rooms, nil
}
