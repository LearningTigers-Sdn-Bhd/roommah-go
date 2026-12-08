package freeunits

import (
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/inventory"
	"app/guards"
	"app/models"
)

type FreeUnitsQuery struct {
	UnitTypeID    int64  `json:"unit_type_id"`
	ArrivalDate   string `json:"arrival_date"`
	DepartureDate string `json:"departure_date"`
}

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	q, err := r.Query[FreeUnitsQuery]()
	if err != nil {
		return web.Fail(err)
	}
	arrival, err := date.Parse(q.ArrivalDate)
	if err != nil {
		return web.Invalid("arrival_date", "valid arrival date required")
	}
	departure, err := date.Parse(q.DepartureDate)
	if err != nil || !departure.After(arrival) {
		return web.Invalid("departure_date", "departure date must be after arrival date")
	}
	ut, err := model.Query[models.UnitType]().WhereEq("property_id", prop.ID).WhereEq("id", q.UnitTypeID).First(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	if ut.IsBedType() {
		beds, err := inventory.FreeBeds(r, prop.ID, ut.ID, arrival, departure)
		if err != nil {
			return web.Fail(err)
		}
		wholeUnits, err := inventory.FreeWholeDorms(r, prop.ID, ut.ID, arrival, departure)
		if err != nil {
			return web.Fail(err)
		}
		return web.JSON(map[string]any{"units": []models.Unit{}, "beds": beds, "wholeUnits": wholeUnits})
	}
	units, err := inventory.FreeUnits(r, prop.ID, ut.ID, arrival, departure)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"units": units, "beds": []models.Bed{}, "wholeUnits": []inventory.WholeDormOption{}})
}
