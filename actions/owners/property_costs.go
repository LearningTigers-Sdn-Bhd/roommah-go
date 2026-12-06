package owners

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

var (
	ErrCostNameRequired    = errors.New("enter a cost name")
	ErrCostAmountInvalid   = errors.New("amount must be greater than 0.00 with at most 2 decimals")
	ErrCostCategoryInvalid = errors.New("invalid property cost category")
	ErrCostRecurrenceBad   = errors.New("recurrence must be once or monthly")
	ErrCostScopeInvalid    = errors.New("scope must be all_units or chosen_units")
	ErrCostAllocationBad   = errors.New("allocation must be equally or by_nights")
	ErrCostDatesInvalid    = errors.New("end date is only allowed for monthly costs and cannot be before start date")
	ErrCostUnitsRequired   = errors.New("choose at least one active unit of this property")
	ErrCostUnitNotFound    = errors.New("chosen unit not found in this property")
	ErrCostAlreadyArchived = errors.New("this property cost is already archived")
	ErrCostStopNotMonthly  = errors.New("only monthly costs can be stopped")
	ErrCostStopBeforeStart = errors.New("stop month cannot be before the cost start month")
)

type PropertyCostInput struct {
	StayID     *int64
	Name       string
	Category   models.PropertyCostCategory
	Amount     numeric.Decimal
	Recurrence models.CostRecurrence
	StartsOn   date.Date
	EndsOn     *date.Date
	Scope      models.CostScope
	Allocation models.CostAllocation
	Notes      *string
	UnitIDs    []int64
}

type PropertyCostRow struct {
	StayID        *int64   `json:"stayId"`
	ID            int64    `json:"id"`
	Name          string   `json:"name"`
	Category      string   `json:"category"`
	CategoryLabel string   `json:"categoryLabel"`
	Amount        string   `json:"amount"`
	Recurrence    string   `json:"recurrence"`
	StartsOn      string   `json:"startsOn"`
	EndsOn        *string  `json:"endsOn"`
	Scope         string   `json:"scope"`
	Allocation    string   `json:"allocation"`
	AllocationLbl string   `json:"allocationLabel"`
	Notes         *string  `json:"notes"`
	UnitIDs       []int64  `json:"unitIds"`
	UnitNames     []string `json:"unitNames"`
}

func CreatePropertyCost(ctx context.Context, prop *models.Property, actor *models.User, input PropertyCostInput) (models.PropertyCost, error) {
	clean, unitIDs, err := validatePropertyCostInput(input)
	if err != nil {
		return models.PropertyCost{}, err
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (models.PropertyCost, error) {
		if err := validateCostTarget(ctx, prop.ID, clean, unitIDs); err != nil {
			return models.PropertyCost{}, err
		}

		var createdBy *int64
		if actor != nil {
			createdBy = new(actor.ID)
		}
		clean.PropertyID = prop.ID
		clean.CreatedBy = createdBy
		if err := model.Create(ctx, &clean); err != nil {
			return models.PropertyCost{}, err
		}
		if err := replaceCostUnitsTx(ctx, prop.ID, clean.ID, clean.Scope, unitIDs); err != nil {
			return models.PropertyCost{}, err
		}

		err := core.LogActivity(ctx, new(prop.ID), actor, "property_cost.created", "property_cost", clean.ID, map[string]any{
			"name": clean.Name, "amount": clean.Amount.String(), "recurrence": clean.Recurrence, "scope": clean.Scope, "allocation": clean.Allocation, "stay_id": clean.StayID,
		})
		return clean, err
	})
}

func UpdatePropertyCost(ctx context.Context, prop *models.Property, actor *models.User, costID int64, input PropertyCostInput) (models.PropertyCost, error) {
	clean, unitIDs, err := validatePropertyCostInput(input)
	if err != nil {
		return models.PropertyCost{}, err
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (models.PropertyCost, error) {
		cost, err := lockPropertyCost(ctx, prop.ID, costID)
		if err != nil {
			return models.PropertyCost{}, err
		}
		if cost.IsArchived() {
			return models.PropertyCost{}, ErrCostAlreadyArchived
		}
		if err := validateCostTarget(ctx, prop.ID, clean, unitIDs); err != nil {
			return models.PropertyCost{}, err
		}

		cost.Name, cost.Category, cost.Amount = clean.Name, clean.Category, clean.Amount
		cost.Recurrence, cost.StartsOn, cost.EndsOn = clean.Recurrence, clean.StartsOn, clean.EndsOn
		cost.Scope, cost.Allocation, cost.Notes, cost.StayID = clean.Scope, clean.Allocation, clean.Notes, clean.StayID
		if err := model.Save(ctx, &cost); err != nil {
			return models.PropertyCost{}, err
		}
		if err := replaceCostUnitsTx(ctx, prop.ID, cost.ID, cost.Scope, unitIDs); err != nil {
			return models.PropertyCost{}, err
		}

		err = core.LogActivity(ctx, new(prop.ID), actor, "property_cost.updated", "property_cost", cost.ID, map[string]any{
			"name": cost.Name, "amount": cost.Amount.String(), "recurrence": cost.Recurrence, "stay_id": cost.StayID,
		})
		return cost, err
	})
}

func StopPropertyCost(ctx context.Context, prop *models.Property, actor *models.User, costID int64, monthYYYYMM string) (models.PropertyCost, error) {
	t, err := time.Parse("2006-01", strings.TrimSpace(monthYYYYMM))
	if err != nil {
		return models.PropertyCost{}, ErrCostDatesInvalid
	}
	stopEnd := monthEnd(date.Date{Year: t.Year(), Month: t.Month(), Day: 1})

	return db.TransactionValue(ctx, func(ctx context.Context) (models.PropertyCost, error) {
		cost, err := lockPropertyCost(ctx, prop.ID, costID)
		if err != nil {
			return models.PropertyCost{}, err
		}
		if cost.IsArchived() {
			return models.PropertyCost{}, ErrCostAlreadyArchived
		}
		if cost.Recurrence != models.CostMonthly {
			return models.PropertyCost{}, ErrCostStopNotMonthly
		}
		if stopEnd.Before(cost.StartsOn) {
			return models.PropertyCost{}, ErrCostStopBeforeStart
		}

		cost.EndsOn = &stopEnd
		if err := model.Save(ctx, &cost); err != nil {
			return models.PropertyCost{}, err
		}
		err = core.LogActivity(ctx, new(prop.ID), actor, "property_cost.stopped", "property_cost", cost.ID, map[string]any{
			"name": cost.Name, "ends_on": stopEnd.String(),
		})
		return cost, err
	})
}

func ArchivePropertyCost(ctx context.Context, prop *models.Property, actor *models.User, costID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		cost, err := lockPropertyCost(ctx, prop.ID, costID)
		if err != nil {
			return err
		}
		if cost.IsArchived() {
			return ErrCostAlreadyArchived
		}
		now := date.Now(ctx)
		cost.ArchivedAt = &now
		if err := model.Save(ctx, &cost); err != nil {
			return err
		}
		return core.LogActivity(ctx, new(prop.ID), actor, "property_cost.archived", "property_cost", cost.ID, map[string]any{
			"name": cost.Name,
		})
	})
}

func ListPropertyCosts(ctx context.Context, prop *models.Property, monthFilter string) ([]PropertyCostRow, []UnitOptionView, error) {
	unitByID, unitOpts, err := loadActiveUnitOptions(ctx, prop.ID)
	if err != nil {
		return nil, nil, err
	}

	var costs []models.PropertyCost
	if strings.TrimSpace(monthFilter) != "" && monthFilter != "all" {
		t, err := time.Parse("2006-01", strings.TrimSpace(monthFilter))
		if err != nil {
			return nil, nil, ErrOwnerInvalidMonth
		}
		m := date.Date{Year: t.Year(), Month: t.Month(), Day: 1}
		costs, err = queryCostsApplyingToMonth(ctx, prop.ID, m, false)
		if err != nil {
			return nil, nil, err
		}
	} else {
		costs, err = model.Query[models.PropertyCost]().
			WhereEq("property_id", prop.ID).WhereNull("archived_at").OrderByDesc("starts_on").OrderByDesc("id").Get(ctx)
		if err != nil {
			return nil, nil, err
		}
	}

	links, err := db.Select[models.PropertyCostUnit](ctx, "select property_cost_id, unit_id, property_id from property_cost_units where property_id = ? order by unit_id asc", prop.ID)
	if err != nil {
		return nil, nil, err
	}
	unitsByCost := map[int64][]int64{}
	for _, l := range links {
		unitsByCost[l.PropertyCostID] = append(unitsByCost[l.PropertyCostID], l.UnitID)
	}

	rows := make([]PropertyCostRow, 0, len(costs))
	for _, c := range costs {
		var ends *string
		if c.EndsOn != nil {
			s := c.EndsOn.String()
			ends = &s
		}
		uids := unitsByCost[c.ID]
		names := make([]string, 0, len(uids))
		for _, id := range uids {
			if u, ok := unitByID[id]; ok {
				names = append(names, u.Name)
			}
		}
		rows = append(rows, PropertyCostRow{
			ID: c.ID, StayID: c.StayID, Name: c.Name, Category: string(c.Category), CategoryLabel: c.Category.Label(),
			Amount: c.Amount.Round(2).String(), Recurrence: string(c.Recurrence),
			StartsOn: c.StartsOn.String(), EndsOn: ends, Scope: string(c.Scope),
			Allocation: string(c.Allocation), AllocationLbl: c.Allocation.Label(),
			Notes: c.Notes, UnitIDs: uids, UnitNames: names,
		})
	}
	return rows, unitOpts, nil
}

func queryCostsApplyingToMonth(ctx context.Context, propertyID int64, firstDay date.Date, poolOnly bool) ([]models.PropertyCost, error) {
	lastDay := monthEnd(firstDay)
	return db.Select[models.PropertyCost](ctx, `
		select c.* from property_costs c
		where c.property_id = ? and c.archived_at is null
			and (not ?::boolean or not exists(select 1 from stays s where s.property_id=c.property_id and s.id=c.stay_id and s.free_stay_kind<>'standard'))
		  and (
			(recurrence = 'once' and starts_on >= ? and starts_on <= ?)
			or
			(recurrence = 'monthly' and starts_on <= ? and (ends_on is null or ends_on >= ?))
		  )
		order by id asc
	`, propertyID, poolOnly, firstDay, lastDay, lastDay, firstDay)
}

func validatePropertyCostInput(input PropertyCostInput) (models.PropertyCost, []int64, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return models.PropertyCost{}, nil, ErrCostNameRequired
	}
	if !models.IsValidPropertyCostCategory(input.Category) {
		return models.PropertyCost{}, nil, ErrCostCategoryInvalid
	}
	if input.Amount.Sign() <= 0 || !input.Amount.Equal(input.Amount.Round(2)) {
		return models.PropertyCost{}, nil, ErrCostAmountInvalid
	}
	if !models.IsValidCostRecurrence(input.Recurrence) {
		return models.PropertyCost{}, nil, ErrCostRecurrenceBad
	}
	if !models.IsValidCostScope(input.Scope) {
		return models.PropertyCost{}, nil, ErrCostScopeInvalid
	}
	if !models.IsValidCostAllocation(input.Allocation) {
		return models.PropertyCost{}, nil, ErrCostAllocationBad
	}
	if input.EndsOn != nil && (input.Recurrence != models.CostMonthly || input.EndsOn.Before(input.StartsOn)) {
		return models.PropertyCost{}, nil, ErrCostDatesInvalid
	}
	unitIDs := core.DedupePositiveIDs(input.UnitIDs)
	if input.Scope == models.CostScopeChosenUnits && len(unitIDs) == 0 {
		return models.PropertyCost{}, nil, ErrCostUnitsRequired
	}
	if input.Scope == models.CostScopeAllUnits {
		unitIDs = nil
	}

	return models.PropertyCost{
		Name: name, StayID: input.StayID, Category: input.Category, Amount: input.Amount.Round(2),
		Recurrence: input.Recurrence, StartsOn: input.StartsOn, EndsOn: input.EndsOn,
		Scope: input.Scope, Allocation: input.Allocation, Notes: core.TrimOptional(input.Notes),
	}, unitIDs, nil
}

func verifyUnitsActiveInProperty(ctx context.Context, propertyID int64, unitIDs []int64) error {
	for _, uid := range unitIDs {
		u, err := model.Query[models.Unit]().WhereEq("id", uid).WhereEq("property_id", propertyID).First(ctx)
		if db.IsNotFound(err) {
			return ErrCostUnitNotFound
		}
		if err != nil {
			return err
		}
		if u.IsArchived() {
			return ErrCostUnitsRequired
		}
	}
	return nil
}

func replaceCostUnitsTx(ctx context.Context, propertyID, costID int64, scope models.CostScope, unitIDs []int64) error {
	if _, err := db.Exec(ctx, "delete from property_cost_units where property_cost_id = ?", costID); err != nil {
		return err
	}
	if scope != models.CostScopeChosenUnits {
		return nil
	}
	for _, uid := range unitIDs {
		if _, err := db.Exec(ctx, "insert into property_cost_units (property_cost_id, unit_id, property_id) values (?, ?, ?)", costID, uid, propertyID); err != nil {
			return err
		}
	}
	return nil
}

func lockPropertyCost(ctx context.Context, propertyID, costID int64) (models.PropertyCost, error) {
	return db.SelectOne[models.PropertyCost](ctx, "select * from property_costs where id = ? and property_id = ? for update", costID, propertyID)
}
