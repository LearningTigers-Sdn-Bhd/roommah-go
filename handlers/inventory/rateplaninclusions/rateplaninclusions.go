package rateplaninclusions

import (
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/actions/core"
	"app/actions/inventory"
	"app/guards"
	"app/models"
)

type inclusionRowPayload struct {
	ID              *int64                `json:"id"`
	ChargeItemID    *int64                `json:"charge_item_id"`
	MealPeriodID    *int64                `json:"meal_period_id"`
	ChargingUnit    models.ChargingUnit   `json:"charging_unit"`
	Quantity        int                   `json:"quantity"`
	AllocatedAmount *numeric.Decimal      `json:"allocated_amount"`
	StartsOn        models.InclusionStart `json:"starts_on"`
	EndsOn          models.InclusionEnd   `json:"ends_on"`
}

type updateForm struct {
	Inclusions []inclusionRowPayload `json:"inclusions"`
}

type mealPeriodOption struct {
	ID              int64                 `json:"id"`
	Name            string                `json:"name"`
	Active          bool                  `json:"active"`
	DefaultStartsOn models.InclusionStart `json:"defaultStartsOn"`
	DefaultEndsOn   models.InclusionEnd   `json:"defaultEndsOn"`
}

func Edit(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	planID, err := r.PathInt("plan")
	if err != nil {
		return web.Fail(err)
	}
	plan, err := model.Query[models.RatePlan]().WhereEq("property_id", prop.ID).WhereEq("id", planID).First(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	inclusions, err := inventory.RatePlanInclusions(r, prop.ID, plan.ID)
	if err != nil {
		return web.Fail(err)
	}
	chargeItems, mealPeriods, err := pickableRefs(r, prop.ID, inclusions)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Rates/Inclusions", inertia.Props{
		"plan":                plan,
		"inclusions":          inclusions,
		"chargeItems":         chargeItems,
		"mealPeriods":         mealPeriods,
		"chargingUnitOptions": models.ChargingUnitOptions(),
		"startsOnOptions":     models.InclusionStartOptions(),
		"endsOnOptions":       models.InclusionEndOptions(),
		"currency":            prop.Currency,
		"url":                 fmt.Sprintf("/p/%s/rates/plans/%d/inclusions", prop.Code, plan.ID),
		"listUrl":             "/p/" + prop.Code + "/rates/plans",
	})
}

func Update(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	planID, err := r.PathInt("plan")
	if err != nil {
		return web.Fail(err)
	}
	if _, err := model.Query[models.RatePlan]().WhereEq("property_id", prop.ID).WhereEq("id", planID).First(r); db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	} else if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[updateForm]()
	if err != nil {
		return web.Fail(err)
	}
	items, fieldErr, fieldMsg := validateFormRows(r, prop.ID, form.Inclusions)
	if fieldErr != "" {
		return web.Invalid(fieldErr, fieldMsg)
	}
	redirectURL := fmt.Sprintf("/p/%s/rates/plans/%d/inclusions", prop.Code, planID)
	if _, err := inventory.SaveRatePlanInclusions(r, prop, models.CurrentUser(r), planID, items); err != nil {
		if errors.Is(err, inventory.ErrInclusionStale) {
			inertia.Flash(r, "toast", map[string]string{"type": "error", "message": err.Error()})
			return web.Redirect(redirectURL)
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", map[string]string{"type": "success", "message": "Inclusions saved."})
	return web.Redirect(redirectURL)
}

func validateFormRows(r *web.Request, propertyID int64, rows []inclusionRowPayload) ([]inventory.InclusionInput, string, string) {
	items := make([]inventory.InclusionInput, 0, len(rows))
	for i, row := range rows {
		prefix := fmt.Sprintf("inclusions.%d.", i)
		if row.ChargeItemID == nil || *row.ChargeItemID < 1 {
			return nil, prefix + "charge_item_id", "Select a charge item."
		}
		if ok, _ := db.SelectOne[bool](r, "select exists(select 1 from charge_items where id = ? and property_id = ?)", *row.ChargeItemID, propertyID); !ok {
			return nil, prefix + "charge_item_id", "Select a charge item for this property."
		}
		if row.MealPeriodID != nil {
			if ok, _ := db.SelectOne[bool](r, "select exists(select 1 from meal_periods where id = ? and property_id = ?)", *row.MealPeriodID, propertyID); !ok {
				return nil, prefix + "meal_period_id", "Select a meal period for this property."
			}
		}
		if !models.IsValidChargingUnit(row.ChargingUnit) {
			return nil, prefix + "charging_unit", "Select a valid charging unit."
		}
		if row.Quantity < 1 {
			return nil, prefix + "quantity", "Quantity must be at least 1."
		}
		if row.AllocatedAmount == nil || row.AllocatedAmount.Sign() < 0 || !row.AllocatedAmount.Equal(row.AllocatedAmount.Round(2)) {
			return nil, prefix + "allocated_amount", "Enter a non-negative amount with at most two decimal places."
		}
		if !row.StartsOn.IsValid() {
			return nil, prefix + "starts_on", "Select a valid start day."
		}
		if !row.EndsOn.IsValid() {
			return nil, prefix + "ends_on", "Select a valid end day."
		}
		items = append(items, inventory.InclusionInput{
			ID: row.ID, ChargeItemID: *row.ChargeItemID, MealPeriodID: row.MealPeriodID,
			ChargingUnit: row.ChargingUnit, Quantity: row.Quantity, AllocatedAmount: *row.AllocatedAmount,
			StartsOn: row.StartsOn, EndsOn: row.EndsOn,
		})
	}
	return items, "", ""
}

func pickableRefs(r *web.Request, propertyID int64, inclusions []models.RatePlanInclusion) ([]models.ChargeItem, []mealPeriodOption, error) {
	usedItems := make(map[int64]bool, len(inclusions))
	usedPeriods := make(map[int64]bool, len(inclusions))
	for _, inc := range inclusions {
		usedItems[inc.ChargeItemID] = true
		if inc.MealPeriodID != nil {
			usedPeriods[*inc.MealPeriodID] = true
		}
	}
	allItems, err := model.Query[models.ChargeItem]().WhereEq("property_id", propertyID).OrderBy("position").OrderBy("name").Get(r)
	if err != nil {
		return nil, nil, err
	}
	items := make([]models.ChargeItem, 0, len(allItems))
	for _, c := range allItems {
		if c.Active || usedItems[c.ID] {
			items = append(items, c)
		}
	}
	allPeriods, err := core.MealPeriods(r, propertyID)
	if err != nil {
		return nil, nil, err
	}
	periods := make([]mealPeriodOption, 0, len(allPeriods))
	for _, p := range allPeriods {
		if !p.Active && !usedPeriods[p.ID] {
			continue
		}
		starts, ends := models.InclusionStartArrivalDay, models.InclusionEndDepartureDay
		if def, ok := models.DefaultMealPeriodFromName(p.Name); ok {
			starts, ends = def.InclusionStart(), def.InclusionEnd()
		}
		periods = append(periods, mealPeriodOption{
			ID: p.ID, Name: p.Name, Active: p.Active, DefaultStartsOn: starts, DefaultEndsOn: ends,
		})
	}
	return items, periods, nil
}
