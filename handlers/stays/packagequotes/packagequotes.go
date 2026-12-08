package packagequotes

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/inventory"
	"app/guards"
	"app/models"
)

type quoteRoomInput struct {
	UnitTypeID *int64 `json:"unit_type_id"`
	Adults     int    `json:"adults"`
	ChildAges  []int  `json:"child_ages"`
}

type quoteForm struct {
	RatePlanID int64            `json:"rate_plan_id"`
	StartDate  date.Date        `json:"start_date"`
	UnitTypeID int64            `json:"unit_type_id"`
	Rooms      []quoteRoomInput `json:"rooms"`
}

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	form, err := r.Bind[quoteForm]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.Rooms) == 0 || len(form.Rooms) > 50 {
		return web.Invalid("rooms", "Enter between 1 and 50 units.")
	}
	lines := make([]inventory.PackageLineInput, 0, len(form.Rooms))
	for i, room := range form.Rooms {
		if room.Adults < 0 || (room.Adults == 0 && len(room.ChildAges) != 1) {
			return web.Invalid(fmt.Sprintf("rooms.%d.adults", i), "At least one adult is required.")
		}
		if len(room.ChildAges) > 10 {
			return web.Invalid(fmt.Sprintf("rooms.%d.child_ages", i), "At most 10 children per unit.")
		}
		for j, age := range room.ChildAges {
			if age < 0 || age > 17 {
				return web.Invalid(fmt.Sprintf("rooms.%d.child_ages.%d", i, j), "Child age must be between 0 and 17.")
			}
		}
		utID := form.UnitTypeID
		if room.UnitTypeID != nil && *room.UnitTypeID > 0 {
			utID = *room.UnitTypeID
		}
		lines = append(lines, inventory.PackageLineInput{UnitTypeID: utID, Adults: room.Adults, ChildAges: room.ChildAges})
	}
	plan, err := model.Query[models.RatePlan]().WhereEq("property_id", prop.ID).WhereEq("id", form.RatePlanID).First(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	lines, err = inventory.ExpandPackageBedLines(r, prop.ID, plan, lines)
	if errors.Is(err, inventory.ErrRatePlanMismatch) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Invalid("rooms", err.Error())
	}
	quote, err := inventory.QuotePackageLines(r, plan, form.StartDate, lines)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		if errors.Is(err, inventory.ErrAdultsExceedUnitMax) || errors.Is(err, inventory.ErrStayAdultsInvalid) {
			return web.Invalid("rooms", err.Error())
		}
		if errors.Is(err, inventory.ErrPackagePriceMissing) || errors.Is(err, inventory.ErrPackageBelowInclusions) ||
			errors.Is(err, inventory.ErrChildPriceMissing) || errors.Is(err, inventory.ErrDayUsePlan) ||
			errors.Is(err, inventory.ErrRatePlanArchived) || errors.Is(err, inventory.ErrRateUnitTypeNotLinked) {
			return web.Invalid("rate_plan_id", err.Error())
		}
		return web.Fail(err)
	}
	return web.JSON(quote)
}
