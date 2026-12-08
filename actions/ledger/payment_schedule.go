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
	Kind        models.PaymentStageKind   `json:"kind"`
	Label       string                    `json:"label"`
	Amount      numeric.Decimal           `json:"amount"`
	DueAt       time.Time                 `json:"due_at"`
	StatusLabel string                    `json:"status_label"`
	Status      models.PaymentStageStatus `json:"status"`
}

type ReservationPaymentSchedule struct {
	Bill      *AgentBill      `json:"-"`
	Stages    []PaymentStage  `json:"stages"`
	Total     numeric.Decimal `json:"total"`
	Paid      numeric.Decimal `json:"paid"`
	LeftToPay numeric.Decimal `json:"left_to_pay"`
}

func ViewReservationPaymentSchedule(ctx context.Context, prop *models.Property, group models.StayGroup) (ReservationPaymentSchedule, error) {
	view := ReservationPaymentSchedule{Stages: []PaymentStage{}}
	if group.CompanyID == nil {
		return view, nil
	}
	company, err := model.Query[models.Company]().WhereEq("property_id", prop.ID).WhereEq("id", *group.CompanyID).First(ctx)
	if err != nil {
		return view, err
	}
	bill, err := BuildAgentBill(ctx, prop, group)
	if err != nil {
		return view, err
	}
	if company.HasPaymentSchedule() && group.DepositDueAt != nil {
		channel, err := groupHasChannelBooking(ctx, prop.ID, group.ID)
		if err != nil {
			return view, err
		}
		if !channel {
			view = paymentScheduleFromBill(ctx, prop, group, bill)
			pending, err := db.SelectOne[bool](ctx, `select exists(select 1 from payment_proofs
				where property_id = ? and stay_group_id = ? and status = ?)`, prop.ID, group.ID, models.PaymentProofSubmitted)
			if err != nil {
				return view, err
			}
			if pending {
				for i := range view.Stages {
					if view.Stages[i].Status != models.PaymentStagePaid {
						view.Stages[i].Status = models.PaymentStageProof
						break
					}
				}
			}
		}
	}
	for i := range view.Stages {
		view.Stages[i].StatusLabel = view.Stages[i].Status.Label()
	}
	view.Bill = &bill
	return view, nil
}

func paymentScheduleFromBill(ctx context.Context, prop *models.Property, group models.StayGroup, bill AgentBill) ReservationPaymentSchedule {
	view := ReservationPaymentSchedule{Total: bill.Agent.Total, Paid: bill.Paid}
	view.LeftToPay = view.Total.Sub(view.Paid).Round(2)
	if view.LeftToPay.Sign() < 0 {
		view.LeftToPay = numeric.FromInt(0).Round(2)
	}
	view.Stages = reservationStages(group, view.Total, view.Paid, date.Now(ctx), core.PropertyLocation(ctx, prop.ID))
	return view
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

// NextDue returns the first unpaid stage and the amount still needed to cover it.
func (s ReservationPaymentSchedule) NextDue() (PaymentStage, numeric.Decimal, bool) {
	var threshold numeric.Decimal
	for _, stage := range s.Stages {
		threshold = threshold.Add(stage.Amount)
		if stage.Status != models.PaymentStagePaid {
			return stage, threshold.Sub(s.Paid).Round(2), true
		}
	}
	return PaymentStage{}, numeric.Decimal{}, false
}
