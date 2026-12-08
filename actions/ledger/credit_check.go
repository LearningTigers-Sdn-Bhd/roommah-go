package ledger

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/numeric"

	"app/actions/core"
	"app/guards"
	"app/models"
)

var ErrCreditLimitExceeded = errors.New("credit_limit_exceeded")

type CreditCheck struct {
	Exposure numeric.Decimal  `json:"exposure"`
	Limit    *numeric.Decimal `json:"limit"`
	OverBy   numeric.Decimal  `json:"overBy"`
}

func (c CreditExposure) Check(additional numeric.Decimal) CreditCheck {
	result := CreditCheck{Exposure: c.Exposure, Limit: c.Limit, OverBy: numeric.FromInt(0).Round(2)}
	if c.Limit != nil {
		if over := c.Exposure.Add(additional).Sub(*c.Limit); over.Sign() > 0 {
			result.OverBy = over.Round(2)
		}
	}
	return result
}

type CreditLimitRefusal struct {
	CreditCheck
	Currency string
}

func (e *CreditLimitRefusal) Error() string {
	return fmt.Sprintf("This would exceed the company credit limit of %s %s by %s %s. Current exposure is %s %s.",
		e.Currency, e.Limit, e.Currency, e.OverBy, e.Currency, e.Exposure)
}

func (e *CreditLimitRefusal) Unwrap() error { return ErrCreditLimitExceeded }

type creditAction string

const (
	creditCreateBooking creditAction = "create_reservation"
	creditChangeCompany creditAction = "change_reservation_company"
	creditCheckIn       creditAction = "check_in"
)

func checkInCompanyCredit(ctx context.Context, prop *models.Property, actor *models.User, groupID int64, reasons []string) error {
	group, err := LockStayGroup(ctx, prop.ID, groupID)
	if err != nil || group.CompanyID == nil {
		return err
	}
	var reason *string
	if len(reasons) > 0 {
		reason = &reasons[0]
	}
	return enforceCompanyCredit(ctx, prop, actor, *group.CompanyID, creditCheckIn, numeric.FromInt(0), reason)
}

func enforceCompanyCredit(ctx context.Context, prop *models.Property, actor *models.User, companyID int64, action creditAction, additional numeric.Decimal, reason *string) error {
	figures, err := CompanyCreditExposure(ctx, prop.ID, companyID)
	if err != nil {
		return err
	}
	check := figures.Check(additional)
	if check.OverBy.Sign() <= 0 {
		return nil
	}
	refusal := &CreditLimitRefusal{CreditCheck: check, Currency: prop.Currency}
	clean := core.TrimOptional(reason)
	if clean == nil {
		return refusal
	}
	allowed, err := guards.UserHasPropertyPermission(ctx, prop, actor, models.PermCompanyCreditOverride)
	if err != nil {
		return err
	}
	if !allowed {
		return refusal
	}
	return core.LogActivity(ctx, &prop.ID, actor, "credit.overridden", "company", companyID, map[string]any{
		"action": action, "exposure": check.Exposure, "limit": check.Limit, "amount": additional.Round(2),
		"over_by": check.OverBy, "reason": *clean,
	})
}
