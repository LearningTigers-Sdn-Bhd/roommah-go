package inventory

import (
	"context"
	"errors"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

var (
	ErrCompanyRateAccess  = errors.New("choose who can use this rate")
	ErrCompanyRateMarket  = errors.New("choose a company market")
	ErrCompanyRateChannel = errors.New("turn on Front desk or Portal")
	ErrCompanyLinkChannel = errors.New("turn on at least one, or remove the company")
	ErrCompanyRateMode    = errors.New("save Only these companies before adding companies")
	ErrCompanyRateCompany = errors.New("choose active companies at this property")
)

type RatePlanCompanySettings struct {
	Access    models.RatePlanCompanyAccess
	Market    *models.CompanyMarket
	SetMarket bool
	AtDesk    bool
	InPortal  bool
}

func SetRatePlanCompanyAccess(ctx context.Context, propertyID int64, actor *models.User, planID int64, input RatePlanCompanySettings) error {
	return withCompanyRatePlan(ctx, propertyID, planID, func(ctx context.Context, plan models.RatePlan) error {
		if !input.Access.Valid() {
			return ErrCompanyRateAccess
		}
		if input.Market != nil && !input.Market.Valid() {
			return ErrCompanyRateMarket
		}
		market := plan.CompanyMarket
		if input.SetMarket {
			market = input.Market
		}
		if input.Access == models.RatePlanEveryone {
			market = nil
		}
		desk, portal := plan.CompanyAtDesk, plan.CompanyInPortal
		if input.Access == models.RatePlanAllCompanies {
			desk, portal = input.AtDesk, input.InPortal
			if !desk && !portal {
				return ErrCompanyRateChannel
			}
		}
		result, err := db.Exec(ctx, `
			update rate_plans set company_access = ?, company_market = ?, company_at_desk = ?, company_in_portal = ?, updated_at = now()
			where property_id = ? and id = ?
				and (company_access, company_market, company_at_desk, company_in_portal) is distinct from (?, ?, ?, ?)
		`, input.Access, market, desk, portal, propertyID, planID, input.Access, market, desk, portal)
		if err != nil {
			return err
		}
		count, err := result.RowsAffected()
		if err != nil || count == 0 {
			return err
		}
		return core.LogActivity(ctx, &propertyID, actor, "rate_plan.company_access_updated", "rate_plan", planID, map[string]any{
			"from": companySettingsLog(plan.CompanyAccess, plan.CompanyMarket, plan.CompanyAtDesk, plan.CompanyInPortal),
			"to":   companySettingsLog(input.Access, market, desk, portal),
		})
	})
}

func AddRatePlanCompanies(ctx context.Context, propertyID int64, actor *models.User, planID int64, companyIDs []int64) error {
	return withCompanyRatePlan(ctx, propertyID, planID, func(ctx context.Context, plan models.RatePlan) error {
		if plan.CompanyAccess != models.RatePlanSelectedCompanies {
			return ErrCompanyRateMode
		}
		ids := slices.Clone(companyIDs)
		slices.Sort(ids)
		var added []int64
		for _, id := range slices.Compact(ids) {
			_, err := db.SelectOne[int64](ctx, `
				select id from companies where id = ? and property_id = ? and status = 'active' for share
			`, id, propertyID)
			if db.IsNotFound(err) {
				return ErrCompanyRateCompany
			}
			if err != nil {
				return err
			}
			result, err := db.Exec(ctx, `
				insert into company_rate_plans (property_id, company_id, rate_plan_id, at_desk, in_portal)
				values (?, ?, ?, true, true) on conflict (company_id, rate_plan_id) do nothing
			`, propertyID, id, planID)
			if err != nil {
				return err
			}
			count, err := result.RowsAffected()
			if err != nil {
				return err
			}
			if count > 0 {
				added = append(added, id)
			}
		}
		if len(added) == 0 {
			return nil
		}
		return core.LogActivity(ctx, &propertyID, actor, "rate_plan.companies_added", "rate_plan", planID, map[string]any{"company_ids": added})
	})
}

func UpdateRatePlanCompany(ctx context.Context, propertyID int64, actor *models.User, planID, companyID int64, desk, portal bool) error {
	return withCompanyRatePlan(ctx, propertyID, planID, func(ctx context.Context, plan models.RatePlan) error {
		link, err := findRatePlanCompany(ctx, plan, companyID)
		if err != nil {
			return err
		}
		if !desk && !portal {
			return ErrCompanyLinkChannel
		}
		if link.AtDesk == desk && link.InPortal == portal {
			return nil
		}
		if _, err := db.Exec(ctx, "update company_rate_plans set at_desk = ?, in_portal = ?, updated_at = now() where property_id = ? and id = ?", desk, portal, propertyID, link.ID); err != nil {
			return err
		}
		return core.LogActivity(ctx, &propertyID, actor, "rate_plan.company_updated", "rate_plan", planID, map[string]any{
			"company_id": companyID,
			"from":       map[string]bool{"at_desk": link.AtDesk, "in_portal": link.InPortal},
			"to":         map[string]bool{"at_desk": desk, "in_portal": portal},
		})
	})
}

func RemoveRatePlanCompany(ctx context.Context, propertyID int64, actor *models.User, planID, companyID int64) error {
	return withCompanyRatePlan(ctx, propertyID, planID, func(ctx context.Context, plan models.RatePlan) error {
		link, err := findRatePlanCompany(ctx, plan, companyID)
		if err != nil {
			return err
		}
		if err := model.Delete(ctx, &link); err != nil {
			return err
		}
		return core.LogActivity(ctx, &propertyID, actor, "rate_plan.company_removed", "rate_plan", planID, map[string]any{"company_id": companyID})
	})
}

func withCompanyRatePlan(ctx context.Context, propertyID, planID int64, save func(context.Context, models.RatePlan) error) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		plan, err := lockRatePlan(ctx, propertyID, planID)
		if err != nil {
			return err
		}
		if plan.IsArchived() {
			return ErrRatePlanArchived
		}
		return save(ctx, plan)
	})
}

func findRatePlanCompany(ctx context.Context, plan models.RatePlan, companyID int64) (models.CompanyRatePlan, error) {
	return db.SelectOne[models.CompanyRatePlan](ctx, `
		select * from company_rate_plans
		where property_id = ? and rate_plan_id = ? and company_id = ?
	`, plan.PropertyID, plan.ID, companyID)
}

func companySettingsLog(access models.RatePlanCompanyAccess, market *models.CompanyMarket, desk, portal bool) map[string]any {
	return map[string]any{"access": access, "market": market, "at_desk": desk, "in_portal": portal}
}
