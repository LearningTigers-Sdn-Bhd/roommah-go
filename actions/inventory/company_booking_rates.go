package inventory

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"go.laravel.com/db"

	"app/models"
)

type CompanyRateChannel string

const (
	CompanyRateDesk   CompanyRateChannel = "desk"
	CompanyRatePortal CompanyRateChannel = "portal"
)

type CompanyRate struct {
	ID            int64                        `db:"id"`
	Name          string                       `db:"name"`
	PricingBasis  models.PricingBasis          `db:"pricing_basis"`
	FixedNights   *int                         `db:"fixed_nights"`
	CompanyAccess models.RatePlanCompanyAccess `db:"company_access"`
	AtDesk        bool                         `db:"at_desk"`
	InPortal      bool                         `db:"in_portal"`
}

// CompanyBookingRatePlans returns eligible rates in display order. A nil company represents a walk-in.
func CompanyBookingRatePlans(ctx context.Context, propertyID int64, companyID *int64, channel CompanyRateChannel) ([]CompanyRate, error) {
	filter := func(rate CompanyRate) bool { return !rate.AtDesk }
	switch channel {
	case CompanyRateDesk:
	case CompanyRatePortal:
		filter = func(rate CompanyRate) bool {
			return !rate.InPortal || (rate.PricingBasis == models.PricingPackage && rate.FixedNights != nil && *rate.FixedNights == 0)
		}
	default:
		return nil, fmt.Errorf("unknown company rate channel %q", channel)
	}
	rates, err := companyRates(ctx, propertyID, companyID, companyID != nil)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(rates, filter), nil
}

func ConfiguredCompanyRatePlans(ctx context.Context, propertyID, companyID int64) ([]CompanyRate, error) {
	rates, err := companyRates(ctx, propertyID, &companyID, false)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(rates, func(rate CompanyRate) bool {
		return rate.CompanyAccess == models.RatePlanEveryone
	}), nil
}

func companyRates(ctx context.Context, propertyID int64, companyID *int64, activeCompanyRequired bool) ([]CompanyRate, error) {
	return db.Select[CompanyRate](ctx, `
		select p.id, p.name, p.pricing_basis, p.fixed_nights, p.company_access,
			case p.company_access
				when 'everyone' then true
				when 'all' then p.company_at_desk
				else link.at_desk
			end as at_desk,
			case p.company_access
				when 'everyone' then false
				when 'all' then p.company_in_portal
				else link.in_portal
			end as in_portal
		from rate_plans p
		left join companies c on c.property_id = p.property_id and c.id = ?
		left join company_rate_plans link
			on link.property_id = p.property_id and link.rate_plan_id = p.id and link.company_id = c.id
		where p.property_id = ? and p.active and p.archived_at is null
			and (not ? or c.status = 'active')
			and (p.company_access = 'everyone' or
				(c.id is not null and (p.company_market is null or p.company_market = c.market)
					and (p.company_access = 'all' or link.id is not null)))
		order by p.position, p.id
	`, companyID, propertyID, activeCompanyRequired)
}

var ErrPackageCompanyRate = errors.New("Choose a package rate available to this company or walk-in guest.")

func CheckPackageDeskRate(ctx context.Context, plan models.RatePlan, companyID *int64) error {
	if !plan.IsPackage() || plan.CompanyAccess == "" || plan.CompanyAccess == models.RatePlanEveryone {
		return nil
	}
	rates, err := CompanyBookingRatePlans(ctx, plan.PropertyID, companyID, CompanyRateDesk)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(rates, func(rate CompanyRate) bool { return rate.ID == plan.ID }) {
		return ErrPackageCompanyRate
	}
	return nil
}
