package transportboards

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions/transport"
	"app/guards"
	"app/handlers/transport/transporthttp"
	"app/models"
)

func Index(mode models.TransportMode) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		day, err := transporthttp.BoardDate(r)
		if err != nil {
			return transporthttp.Fail(err)
		}
		prop := guards.CurrentProperty(r)
		edit := guards.HasPermission(r, models.PermReservationsManage)
		props := inertia.Props{"mode": mode, "base": transporthttp.Base(r), "date": day,
			"directions": transporthttp.Directions(mode), "canManage": edit,
			"canDispatch": edit && !day.Before(prop.BusinessDate), "canViewGuests": guards.HasPermission(r, models.PermGuestsView)}
		props["jobTypes"] = models.RunJobTypeOptions()
		var board any
		page := "Operations/Transfers"
		if mode == models.TransportBoat {
			boats, readErr := transport.BoatBoardFor(r, prop, day)
			if !guards.HasPermission(r, models.PermGuestsView) {
				boats.HideGuests()
			}
			board, err = boats, readErr
			page = "Operations/Boats"
		} else {
			transfers, readErr := transport.TransfersFor(r, prop, day)
			if !guards.HasPermission(r, models.PermGuestsView) {
				for i := range transfers.Legs {
					transfers.Legs[i].Guest, transfers.Legs[i].Phone = "", nil
				}
			}
			board, err = transfers, readErr
		}
		if err != nil {
			return transporthttp.Fail(err)
		}
		props["board"] = board
		if props["canDispatch"] == true {
			if err := dispatchOptions(r, prop.ID, mode, props); err != nil {
				return web.Fail(err)
			}
		}
		return inertia.Render(page, props)
	}
}

func dispatchOptions(r *web.Request, propertyID int64, mode models.TransportMode, props inertia.Props) error {
	vehicles, err := transport.Vehicles(r, propertyID, []models.TransportMode{mode})
	if err != nil {
		return err
	}
	crew, err := transport.Crew(r, propertyID)
	if err != nil {
		return err
	}
	props["vehicles"], props["crew"] = vehicles, crew
	return nil
}
