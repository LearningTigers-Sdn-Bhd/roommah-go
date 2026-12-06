package seeders

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/actions/owners"
	"app/models"
)

func seedDemoHistory(ctx context.Context, p *demoProperty, today date.Date) error {
	ids, err := seedDemoOwnership(ctx, p)
	if err != nil {
		return err
	}
	paid, free, err := seedDemoHistoricalStays(ctx, p, ids[0])
	if err != nil {
		return err
	}
	initial := p.property.BusinessDate
	audit, err := ledger.RunNightAudit(ctx, &p.property, &p.owner, models.AuditTriggerManual, false, "")
	if err != nil {
		return err
	}
	p.property.BusinessDate = audit.NextDate
	if err := settleDemoStay(ctx, p, paid); err != nil {
		return err
	}
	if _, err := ledger.TransitionStayStatus(ctx, &p.property, &p.owner, free.ID, models.StayCheckedOut); err != nil {
		return err
	}
	for p.property.BusinessDate.Before(today) {
		audit, err := ledger.RunNightAudit(ctx, &p.property, &p.owner, models.AuditTriggerManual, false, "")
		if err != nil {
			return err
		}
		p.property.BusinessDate = audit.NextDate
	}
	for _, id := range ids {
		if _, err := owners.IssueOwnerStatement(ctx, &p.property, &p.owner, id, initial, nil); err != nil {
			return err
		}
	}
	return seedDemoBookings(ctx, p)
}

func seedDemoOwnership(ctx context.Context, p *demoProperty) ([2]int64, error) {
	var ids [2]int64
	for i, name := range []string{"Leena Wong", "Azlan Karim"} {
		owner, err := owners.CreateUnitOwner(ctx, &p.property, &p.owner, owners.UnitOwnerInput{Kind: models.OwnerKindIndividual, Name: name}, "/owner", "/login")
		if err != nil {
			return ids, err
		}
		ids[i] = owner.Owner.ID
	}
	for _, item := range p.inventory[:2] {
		_, err := owners.CreateUnitOwnershipPeriod(ctx, &p.property, &p.owner, owners.OwnershipPeriodInput{
			UnitID: item.unit.ID, StartsOn: p.property.BusinessDate, ManagementFeePercent: numeric.MustParse("20.00"),
			Shares: []owners.OwnershipShareInput{
				{UnitOwnerID: ids[0], SharePercent: numeric.MustParse("60.00")},
				{UnitOwnerID: ids[1], SharePercent: numeric.MustParse("40.00")},
			},
		})
		if err != nil {
			return ids, err
		}
	}
	return ids, nil
}

func settleDemoStay(ctx context.Context, p *demoProperty, stay models.Stay) error {
	summary, err := ledger.BuildStaySummary(ctx, &p.property, stay.ID)
	if err != nil {
		return err
	}
	if summary.FolioBalance.Sign() > 0 {
		if _, err := ledger.RecordCashPayment(ctx, &p.property, &p.owner, stay.ID, ledger.RecordPaymentInput{
			Amount: summary.FolioBalance, Purpose: models.PurposeSettlement, IdempotencyKey: "demo-historical-settlement",
		}); err != nil {
			return err
		}
	}
	_, err = ledger.TransitionStayStatus(ctx, &p.property, &p.owner, stay.ID, models.StayCheckedOut)
	return err
}
