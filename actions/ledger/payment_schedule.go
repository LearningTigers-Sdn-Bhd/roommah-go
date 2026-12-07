package ledger

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

type PaymentStage struct {
	Kind   models.PaymentStageKind   `json:"kind"`
	Label  string                    `json:"label"`
	Amount numeric.Decimal           `json:"amount"`
	DueAt  time.Time                 `json:"due_at"`
	Status models.PaymentStageStatus `json:"status"`
}

type ReservationPaymentSchedule struct {
	Stages    []PaymentStage  `json:"stages"`
	Total     numeric.Decimal `json:"total"`
	Paid      numeric.Decimal `json:"paid"`
	LeftToPay numeric.Decimal `json:"left_to_pay"`
}

func ViewReservationPaymentSchedule(ctx context.Context, prop *models.Property, group models.StayGroup) (ReservationPaymentSchedule, error) {
	view := ReservationPaymentSchedule{Stages: []PaymentStage{}}
	if group.CompanyID == nil || group.DepositDueAt == nil {
		return view, nil
	}
	company, err := model.Query[models.Company]().WhereEq("property_id", prop.ID).WhereEq("id", *group.CompanyID).First(ctx)
	if err != nil || !company.HasPaymentSchedule() {
		return view, err
	}
	posted, err := agentPostedAmounts(ctx, prop.ID, group.ID)
	if err != nil {
		return view, err
	}
	scheduled, err := agentScheduledAmounts(ctx, prop, group)
	if err != nil {
		return view, err
	}
	zone := core.PropertyLocation(ctx, prop.ID)
	view.Total, view.Paid = posted.Total.Add(scheduled).Round(2), posted.Paid.Round(2)
	view.LeftToPay = view.Total.Sub(view.Paid).Round(2)
	if view.LeftToPay.Sign() < 0 {
		view.LeftToPay = numeric.FromInt(0).Round(2)
	}
	view.Stages = reservationStages(group, view.Total, view.Paid, date.Now(ctx), zone)
	return view, nil
}

func reservationStages(group models.StayGroup, total, paid numeric.Decimal, now time.Time, zone *time.Location) []PaymentStage {
	stage := func(kind models.PaymentStageKind, label string, amount, threshold numeric.Decimal, deadline time.Time) PaymentStage {
		status := models.PaymentStageDue
		if paid.Cmp(threshold) >= 0 {
			status = models.PaymentStagePaid
		} else if now.After(deadline) {
			status = models.PaymentStageOverdue
		}
		return PaymentStage{Kind: kind, Label: label, Amount: amount.Round(2), DueAt: deadline.In(zone), Status: status}
	}
	if group.FullPaymentDueAt == nil {
		return []PaymentStage{stage(models.PaymentStageFull, "Full payment", total, total, *group.DepositDueAt)}
	}
	product := total.Mul(numeric.FromInt(int64(*group.DepositPercent)))
	deposit := product.Div(numeric.FromInt(100), 2)
	if deposit.Mul(numeric.FromInt(100)).Cmp(product) < 0 {
		deposit = deposit.Add(numeric.MustParse("0.01"))
	}
	return []PaymentStage{
		stage(models.PaymentStageDeposit, fmt.Sprintf("Deposit %d%%", *group.DepositPercent), deposit, deposit, *group.DepositDueAt),
		stage(models.PaymentStageBalance, "Balance", total.Sub(deposit), total, *group.FullPaymentDueAt),
	}
}

type agentAmounts struct {
	Total numeric.Decimal
	Paid  numeric.Decimal
}

func agentPostedAmounts(ctx context.Context, propertyID, groupID int64) (agentAmounts, error) {
	return db.SelectOne[agentAmounts](ctx, `
		select coalesce(sum(l.amount) filter (where l.kind not in ('payment', 'refund')), 0) as total,
			-coalesce(sum(l.amount) filter (where l.kind in ('payment', 'refund')), 0) as paid
		from folios f join folio_lines l on l.folio_id = f.id
		where f.property_id = ? and f.master_stay_group_id = ? and f.payer_company_id is not null and f.status <> 'voided'
	`, propertyID, groupID)
}
