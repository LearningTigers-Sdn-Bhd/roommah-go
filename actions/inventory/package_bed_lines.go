package inventory

import (
	"context"
	"slices"

	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

func ExpandPackageBedLines(ctx context.Context, propertyID int64, plan models.RatePlan, lines []PackageLineInput) ([]PackageLineInput, error) {
	if len(lines) == 0 {
		return nil, ErrStayAdultsInvalid
	}
	ids := make([]int64, len(lines))
	for i, line := range lines {
		if line.Adults < 0 || line.Adults > MaxGeneratedBeds || len(line.ChildAges) > 50 {
			return nil, ErrStayAdultsInvalid
		}
		for _, age := range line.ChildAges {
			if age < 0 || age > 17 {
				return nil, ErrChildAgesInvalid
			}
		}
		if line.Adults == 0 && len(line.ChildAges) == 0 {
			return nil, ErrStayAdultsInvalid
		}
		ids[i] = line.UnitTypeID
	}
	types, err := model.Query[models.UnitType]().WhereEq("property_id", propertyID).WhereIn("id", ids).
		WhereNull("archived_at").Get(ctx)
	if err != nil {
		return nil, err
	}
	byID := make(map[int64]models.UnitType, len(types))
	hasBeds := false
	for _, unitType := range types {
		byID[unitType.ID] = unitType
		hasBeds = hasBeds || unitType.IsBedType()
	}
	for _, id := range ids {
		if _, ok := byID[id]; !ok {
			return nil, ErrRatePlanMismatch
		}
	}
	if !hasBeds {
		return lines, nil
	}
	freeAges, err := freePackageChildAges(ctx, plan)
	if err != nil {
		return nil, err
	}
	expanded := make([]PackageLineInput, 0, len(lines))
	for _, line := range lines {
		if !byID[line.UnitTypeID].IsBedType() {
			expanded = append(expanded, line)
			continue
		}
		expanded = append(expanded, packageBedsForLine(line, freeAges)...)
	}
	if len(expanded) == 0 || len(expanded) > MaxGeneratedBeds {
		return nil, ErrStayBedsInvalid
	}
	return expanded, nil
}

func freePackageChildAges(ctx context.Context, plan models.RatePlan) (map[int]bool, error) {
	source, err := packageDaySource(ctx, plan)
	if err != nil {
		return nil, err
	}
	groups, err := core.PropertyAgeGroups(ctx, source.PropertyID)
	if err != nil {
		return nil, err
	}
	childPrices, err := PlanChildPrices(ctx, source.PropertyID, source.ID)
	if err != nil {
		return nil, err
	}
	free := make(map[int]bool)
	for _, group := range groups {
		if slices.ContainsFunc(childPrices, func(price models.RatePlanChildPrice) bool {
			return price.AgeGroupID == group.ID && price.Pricing == models.AgePriceFree
		}) {
			for age := group.MinAge; age <= group.MaxAge; age++ {
				free[age] = true
			}
		}
	}
	return free, nil
}

func packageBedsForLine(line PackageLineInput, freeAges map[int]bool) []PackageLineInput {
	beds := make([]PackageLineInput, line.Adults, line.Adults+len(line.ChildAges))
	for i := range beds {
		beds[i] = PackageLineInput{UnitTypeID: line.UnitTypeID, Adults: 1}
	}
	sharing := 0
	for _, age := range line.ChildAges {
		if freeAges[age] && sharing < line.Adults {
			beds[sharing].ChildAges = []int{age}
			sharing++
		} else {
			beds = append(beds, PackageLineInput{UnitTypeID: line.UnitTypeID, ChildAges: []int{age}})
		}
	}
	return beds
}
