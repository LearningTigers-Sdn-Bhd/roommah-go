package propertycosts

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/owners"
	"app/guards"
	"app/models"
)

type CostsQuery struct {
	Month string `json:"month"`
}

type SavePropertyCostForm struct {
	StayID     *int64  `json:"stay_id"`
	Name       string  `json:"name"`
	Category   string  `json:"category"`
	Amount     string  `json:"amount"`
	Recurrence string  `json:"recurrence"`
	StartsOn   string  `json:"starts_on"`
	EndsOn     *string `json:"ends_on"`
	Scope      string  `json:"scope"`
	Allocation string  `json:"allocation"`
	Notes      *string `json:"notes"`
	UnitIDs    []int64 `json:"unit_ids"`
}

func (f *SavePropertyCostForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Category, rule.Required, rule.In("utilities", "maintenance", "cleaning", "supplies", "insurance", "management", "other")),
		rule.Field(&f.Amount, rule.Required),
		rule.Field(&f.Recurrence, rule.Required, rule.In("once", "monthly")),
		rule.Field(&f.StartsOn, rule.Required),
		rule.Field(&f.Scope, rule.Required, rule.In("all_units", "chosen_units")),
		rule.Field(&f.Allocation, rule.Required, rule.In("equally", "by_nights")),
		rule.Field(&f.Notes, rule.Max(500)),
	)
}

func Index(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	q, _ := r.Query[CostsQuery]()
	monthFilter := strings.TrimSpace(q.Month)
	if monthFilter == "" {
		monthFilter = "all"
	}

	costs, units, err := owners.ListPropertyCosts(r, prop, monthFilter)
	if err != nil {
		if errors.Is(err, owners.ErrOwnerInvalidMonth) {
			return web.Invalid("month", "Invalid month format. Use YYYY-MM.")
		}
		return web.Fail(err)
	}

	stays, err := owners.CostStayOptions(r, prop.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Finance/PropertyCosts", inertia.Props{
		"stays":             stays,
		"costs":             costs,
		"units":             units,
		"month":             monthFilter,
		"defaultMonth":      prop.BusinessDate.Format("2006-01"),
		"today":             prop.BusinessDate.String(),
		"currency":          prop.Currency,
		"categoryOptions":   models.PropertyCostCategoryOptions(),
		"recurrenceOptions": models.CostRecurrenceOptions(),
		"scopeOptions":      models.CostScopeOptions(),
		"allocationOptions": models.CostAllocationOptions(),
		"canManage":         guards.HasPermission(r, models.PermOwnerStatementsManage),
		"baseUrl":           "/p/" + prop.Code + "/finance/property-costs",
	})
}

func Store(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	form, err := r.Validate[SavePropertyCostForm]()
	if err != nil {
		return web.Fail(err)
	}
	input, fieldErr, msg := parseCostForm(form)
	if fieldErr != "" {
		return web.Invalid(fieldErr, msg)
	}

	if _, err := owners.CreatePropertyCost(r, prop, models.CurrentUser(r), input); err != nil {
		return mapCostError(err)
	}
	inertia.Flash(r, "toast", "Property cost added.")
	return web.Redirect("/p/" + prop.Code + "/finance/property-costs")
}

func Update(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	costID, err := r.PathInt("cost")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[SavePropertyCostForm]()
	if err != nil {
		return web.Fail(err)
	}
	input, fieldErr, msg := parseCostForm(form)
	if fieldErr != "" {
		return web.Invalid(fieldErr, msg)
	}

	if _, err := owners.UpdatePropertyCost(r, prop, models.CurrentUser(r), costID, input); err != nil {
		return mapCostError(err)
	}
	inertia.Flash(r, "toast", "Property cost updated.")
	return web.Redirect("/p/" + prop.Code + "/finance/property-costs")
}

func Destroy(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	costID, err := r.PathInt("cost")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if err := owners.ArchivePropertyCost(r, prop, models.CurrentUser(r), costID); err != nil {
		return mapCostError(err)
	}
	inertia.Flash(r, "toast", "Property cost archived.")
	return web.Redirect("/p/" + prop.Code + "/finance/property-costs")
}

func parseCostForm(f SavePropertyCostForm) (owners.PropertyCostInput, string, string) {
	amount, err := numeric.Parse(strings.TrimSpace(f.Amount))
	if err != nil {
		return owners.PropertyCostInput{}, "amount", "Enter a valid decimal amount."
	}
	startsOn, err := date.Parse(strings.TrimSpace(f.StartsOn))
	if err != nil {
		return owners.PropertyCostInput{}, "starts_on", "Enter a valid start date (YYYY-MM-DD)."
	}
	var endsOn *date.Date
	if f.EndsOn != nil && strings.TrimSpace(*f.EndsOn) != "" {
		d, err := date.Parse(strings.TrimSpace(*f.EndsOn))
		if err != nil {
			return owners.PropertyCostInput{}, "ends_on", "Enter a valid end date (YYYY-MM-DD)."
		}
		endsOn = &d
	}
	return owners.PropertyCostInput{
		Name:       f.Name,
		Category:   models.PropertyCostCategory(f.Category),
		Amount:     amount,
		Recurrence: models.CostRecurrence(f.Recurrence),
		StartsOn:   startsOn,
		EndsOn:     endsOn,
		Scope:      models.CostScope(f.Scope),
		Allocation: models.CostAllocation(f.Allocation),
		Notes:      f.Notes,
		UnitIDs:    f.UnitIDs,
		StayID:     f.StayID,
	}, "", ""
}

func mapCostError(err error) *web.Response {
	if errors.Is(err, owners.ErrStayExpenseUnit) || errors.Is(err, owners.ErrStayExpenseKind) {
		return web.Invalid("stay_id", err.Error())
	}
	switch {
	case db.IsNotFound(err), errors.Is(err, owners.ErrCostUnitNotFound):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, owners.ErrCostAmountInvalid):
		return web.Invalid("amount", err.Error())
	case errors.Is(err, owners.ErrCostDatesInvalid):
		return web.Invalid("ends_on", err.Error())
	case errors.Is(err, owners.ErrCostUnitsRequired):
		return web.Invalid("unit_ids", err.Error())
	case errors.Is(err, owners.ErrCostNameRequired),
		errors.Is(err, owners.ErrCostCategoryInvalid),
		errors.Is(err, owners.ErrCostRecurrenceBad),
		errors.Is(err, owners.ErrCostScopeInvalid),
		errors.Is(err, owners.ErrCostAllocationBad),
		errors.Is(err, owners.ErrCostAlreadyArchived):
		return web.Invalid("name", err.Error())
	default:
		return web.Fail(err)
	}
}
