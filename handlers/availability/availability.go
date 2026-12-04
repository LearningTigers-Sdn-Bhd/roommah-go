package availability

import (
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	prop := appmiddleware.CurrentProperty(r)
	arrival, err := date.Parse(r.URL.Query().Get("arrival"))
	if err != nil {
		return web.Invalid("arrival", "valid arrival date required")
	}
	departure, err := date.Parse(r.URL.Query().Get("departure"))
	if err != nil || !departure.After(arrival) {
		return web.Invalid("departure", "departure date must be after arrival date")
	}

	types, err := model.Query[models.UnitType]().WhereEq("property_id", prop.ID).WhereNull("archived_at").OrderBy("position").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	typeIDs := make([]int64, len(types))
	for i, ut := range types {
		typeIDs[i] = ut.ID
	}

	nightsByType, err := actions.UnitTypeAvailability(r, prop.ID, typeIDs, arrival, departure)
	if err != nil {
		return web.Fail(err)
	}

	type summaryRow struct {
		UnitTypeID int64                       `json:"unit_type_id"`
		Name       string                      `json:"name"`
		Available  int                         `json:"available"`
		Nights     []actions.NightAvailability `json:"nights"`
	}
	out := make([]summaryRow, 0, len(types))
	for _, ut := range types {
		nights := nightsByType[ut.ID]
		out = append(out, summaryRow{
			UnitTypeID: ut.ID,
			Name:       ut.Name,
			Available:  actions.AvailableForStay(nights),
			Nights:     nights,
		})
	}

	return web.JSON(map[string]any{"unit_types": out})
}
