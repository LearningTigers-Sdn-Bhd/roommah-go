package seeders

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/actions/guestrequests"
	"app/actions/ledger"
	"app/actions/owners"
	"app/models"
)

func seedDemoHistoricalStays(ctx context.Context, p *demoProperty, ownerID int64) (models.Stay, models.Stay, error) {
	start := p.property.BusinessDate
	source, err := demoChannelSource(ctx, p, "Airbnb", "AB")
	if err != nil {
		return models.Stay{}, models.Stay{}, err
	}
	paidInput := demoStay(p.inventory[1], "Maya Goh", start, 1)
	paidInput.BookingSourceID, paidInput.ExternalReference = &source.ID, new("DEMO-AB-1001")
	paid, err := createDemoCheckIn(ctx, p, paidInput)
	if err != nil {
		return models.Stay{}, models.Stay{}, err
	}
	freeInput := demoStay(p.inventory[0], "Leena Wong", start, 1)
	freeInput.FreeStayKind, freeInput.OwnerUseOwnerID = models.StayOwnerUse, &ownerID
	free, err := createDemoCheckIn(ctx, p, freeInput)
	if err != nil {
		return models.Stay{}, models.Stay{}, err
	}
	_, err = owners.CreatePropertyCost(ctx, &p.property, &p.owner, owners.PropertyCostInput{
		StayID: &free.ID, Name: "Owner stay cleaning", Category: models.CostCatCleaning, Amount: numeric.MustParse("45.00"),
		Recurrence: models.CostOnce, StartsOn: start, Scope: models.CostScopeChosenUnits,
		Allocation: models.CostAllocEqually, UnitIDs: []int64{*free.UnitID},
	})
	return paid, free, err
}

func seedDemoBookings(ctx context.Context, p *demoProperty) error {
	start := p.property.BusinessDate
	source, err := demoChannelSource(ctx, p, "Booking.com", "BC")
	if err != nil {
		return err
	}
	planned := demoStay(p.inventory[0], "Farah Tan", start.AddDays(2), 3)
	planned.BookingSourceID, planned.ExternalReference = &source.ID, new("DEMO-BC-2001")
	if _, err := ledger.CreateStay(ctx, &p.property, &p.owner, planned); err != nil {
		return err
	}
	current, err := createDemoCheckIn(ctx, p, demoStay(p.inventory[2], "Nadia Lee", start, 2))
	if err != nil {
		return err
	}
	_, err = guestrequests.Open(ctx, &p.property, &p.owner, guestrequests.Intake{
		StayID: &current.ID, Type: models.GuestRequestHousekeeping, Source: models.GuestRequestMessage, Details: "Two extra bath towels this afternoon.",
	})
	return err
}

func demoStay(item demoUnit, guest string, arrival date.Date, nights int) ledger.CreateStayInput {
	return ledger.CreateStayInput{
		UnitTypeID: item.unit.UnitTypeID, RatePlanID: item.plan.ID, UnitID: &item.unit.ID,
		GuestName: guest, ArrivalDate: arrival, DepartureDate: arrival.AddDays(nights), Adults: 2,
	}
}

func createDemoCheckIn(ctx context.Context, p *demoProperty, input ledger.CreateStayInput) (models.Stay, error) {
	stay, err := ledger.CreateStay(ctx, &p.property, &p.owner, input)
	if err != nil {
		return models.Stay{}, err
	}
	return ledger.TransitionStayStatus(ctx, &p.property, &p.owner, stay.ID, models.StayCheckedIn)
}

func demoChannelSource(ctx context.Context, p *demoProperty, name, letters string) (models.BookingSource, error) {
	return ledger.CreateBookingSource(ctx, &p.property, &p.owner, ledger.BookingSourceInput{
		Name: name, Type: models.SourceOTA, IsActive: true, BadgeLetters: &letters, BadgeColor: "blue",
	})
}
