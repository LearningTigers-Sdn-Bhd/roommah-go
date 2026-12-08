package inventory

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

var (
	ErrPackageLegsNotPackage = errors.New("Package itineraries are only available on active package plans.")
	ErrPackageLegsInvalid    = errors.New("Check the package itinerary stays, nights, and partner plans.")
)

type PackageLegInput struct {
	PropertyID        *int64  `json:"property_id"`
	PartnerRatePlanID *int64  `json:"partner_rate_plan_id"`
	DefaultNights     int     `json:"default_nights"`
	ThirdPartyName    *string `json:"third_party_name"`
}

type PackageLodgeOption struct {
	ID       int64               `json:"id"`
	Code     string              `json:"code"`
	Name     string              `json:"name"`
	IsSeller bool                `json:"isSeller"`
	Plans    []models.EnumOption `json:"plans"`
}

func RatePlanPackageLegs(ctx context.Context, propertyID, planID int64) ([]models.RatePlanPackageLeg, error) {
	return model.Query[models.RatePlanPackageLeg]().
		WhereEq("property_id", propertyID).
		WhereEq("rate_plan_id", planID).
		OrderBy("leg_order").
		Get(ctx)
}

func PackageLodgeOptions(ctx context.Context, prop *models.Property, actor *models.User) ([]PackageLodgeOption, error) {
	out := []PackageLodgeOption{{ID: prop.ID, Code: prop.Code, Name: prop.Name, IsSeller: true, Plans: []models.EnumOption{}}}
	if prop.PropertyGroupID == nil || actor == nil {
		return out, nil
	}
	activeIDs, err := core.ActiveUserPropertyIDs(ctx, actor.ID)
	if err != nil {
		return nil, err
	}
	partners, err := model.Query[models.Property]().
		WhereEq("property_group_id", *prop.PropertyGroupID).
		WhereNe("id", prop.ID).
		WhereNe("status", models.PropertySuspended).
		OrderBy("name").
		Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, partner := range partners {
		if !slices.Contains(activeIDs, partner.ID) {
			continue
		}
		plans, err := complimentaryPlanOptions(ctx, partner.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, PackageLodgeOption{ID: partner.ID, Code: partner.Code, Name: partner.Name, Plans: plans})
	}
	return out, nil
}

func complimentaryPlanOptions(ctx context.Context, propertyID int64) ([]models.EnumOption, error) {
	plans, err := model.Query[models.RatePlan]().
		WhereEq("property_id", propertyID).
		WhereEq("active", true).
		WhereNull("archived_at").
		WhereEq("is_complimentary", true).
		OrderBy("position").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}
	opts := make([]models.EnumOption, len(plans))
	for i, p := range plans {
		opts[i] = models.EnumOption{Value: strconv.FormatInt(p.ID, 10), Label: p.Name}
	}
	return opts, nil
}

func SaveRatePlanPackageLegs(ctx context.Context, prop *models.Property, actor *models.User, planID int64, legs []PackageLegInput) ([]models.RatePlanPackageLeg, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) ([]models.RatePlanPackageLeg, error) {
		plan, err := lockRatePlan(ctx, prop.ID, planID)
		if err != nil {
			return nil, err
		}
		if plan.IsArchived() || !plan.IsPackage() {
			return nil, ErrPackageLegsNotPackage
		}
		rows, err := buildValidatedPackageLegs(ctx, prop, actor, plan, legs)
		if err != nil {
			return nil, err
		}
		existing, err := RatePlanPackageLegs(ctx, prop.ID, plan.ID)
		if err != nil {
			return nil, err
		}
		if packageLegsMatch(existing, rows) {
			return existing, nil
		}
		if _, err := db.Exec(ctx, "delete from rate_plan_package_legs where rate_plan_id = ?", plan.ID); err != nil {
			return nil, err
		}
		for i := range rows {
			if err := model.Create(ctx, &rows[i]); err != nil {
				return nil, err
			}
		}
		if err := core.LogActivity(ctx, new(prop.ID), actor, "rate_plan.package_legs_updated", "rate_plan", plan.ID, nil); err != nil {
			return nil, err
		}
		return rows, nil
	})
}

func buildValidatedPackageLegs(ctx context.Context, prop *models.Property, actor *models.User, plan models.RatePlan, legs []PackageLegInput) ([]models.RatePlanPackageLeg, error) {
	if len(legs) == 0 {
		return nil, nil
	}
	ownCount := 0
	seenPartners := make(map[int64]bool)
	var partnerIDs []int64
	for _, leg := range legs {
		if leg.DefaultNights < 1 || leg.DefaultNights > 30 {
			return nil, ErrPackageLegsInvalid
		}
		if leg.PropertyID == nil {
			if strings.TrimSpace(core.DerefString(leg.ThirdPartyName)) == "" {
				return nil, ErrPackageLegsInvalid
			}
			continue
		}
		if *leg.PropertyID == prop.ID {
			ownCount++
			continue
		}
		if seenPartners[*leg.PropertyID] {
			return nil, ErrPackageLegsInvalid
		}
		seenPartners[*leg.PropertyID] = true
		partnerIDs = append(partnerIDs, *leg.PropertyID)
	}
	if plan.IsDayPackage() {
		if ownCount > 0 || len(partnerIDs) > 0 {
			return nil, ErrPackageLegsInvalid
		}
	} else if ownCount != 1 {
		return nil, ErrPackageLegsInvalid
	}
	if err := checkPartnersAllowed(ctx, prop, actor, partnerIDs); err != nil {
		return nil, err
	}
	return buildLegRows(ctx, prop.ID, plan.ID, legs)
}

func checkPartnersAllowed(ctx context.Context, prop *models.Property, actor *models.User, partnerIDs []int64) error {
	if len(partnerIDs) == 0 {
		return nil
	}
	if prop.PropertyGroupID == nil || actor == nil {
		return ErrPackageLegsInvalid
	}
	activeIDs, err := core.ActiveUserPropertyIDs(ctx, actor.ID)
	if err != nil {
		return err
	}
	for _, id := range partnerIDs {
		if !slices.Contains(activeIDs, id) {
			return ErrPackageLegsInvalid
		}
		inGroup, err := db.SelectOne[bool](ctx, `
			select exists(select 1 from properties where id = ? and property_group_id = ? and status <> 'suspended')
		`, id, *prop.PropertyGroupID)
		if err != nil || !inGroup {
			return ErrPackageLegsInvalid
		}
	}
	return nil
}

func buildLegRows(ctx context.Context, propID, planID int64, legs []PackageLegInput) ([]models.RatePlanPackageLeg, error) {
	rows := make([]models.RatePlanPackageLeg, 0, len(legs))
	for i, leg := range legs {
		isPartner := leg.PropertyID != nil && *leg.PropertyID != propID
		isThirdParty := leg.PropertyID == nil
		var partnerPlanID *int64
		if isPartner {
			if leg.PartnerRatePlanID == nil {
				return nil, ErrPackageLegsInvalid
			}
			ok, err := db.SelectOne[bool](ctx, `
				select exists(
					select 1 from rate_plans
					where id = ? and property_id = ? and active = true and archived_at is null and is_complimentary = true
				)
			`, *leg.PartnerRatePlanID, *leg.PropertyID)
			if err != nil || !ok {
				return nil, ErrPackageLegsInvalid
			}
			partnerPlanID = leg.PartnerRatePlanID
		}
		var thirdParty *string
		if isThirdParty {
			thirdParty = core.TrimOptional(leg.ThirdPartyName)
		}
		rows = append(rows, models.RatePlanPackageLeg{
			PropertyID: propID, RatePlanID: planID, LegOrder: i + 1,
			LegPropertyID: leg.PropertyID, PartnerRatePlanID: partnerPlanID,
			DefaultNights: leg.DefaultNights, ThirdPartyName: thirdParty,
		})
	}
	return rows, nil
}

func packageLegsMatch(a, b []models.RatePlanPackageLeg) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].LegOrder != b[i].LegOrder ||
			!equalInt64Ptr(a[i].LegPropertyID, b[i].LegPropertyID) ||
			!equalInt64Ptr(a[i].PartnerRatePlanID, b[i].PartnerRatePlanID) ||
			a[i].DefaultNights != b[i].DefaultNights ||
			!equalStringPtr(a[i].ThirdPartyName, b[i].ThirdPartyName) {
			return false
		}
	}
	return true
}
