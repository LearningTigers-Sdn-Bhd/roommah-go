package ledger

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/access"
	"app/actions/inventory"
	"app/models"
)

type preparedInclusionPosting struct {
	line    inventory.InclusionLine
	item    models.ChargeItem
	folioID int64
	taxes   []models.Tax
}

func isFirstStayNight(ctx context.Context, stayID int64, nightDate date.Date) (bool, error) {
	earlier, err := db.SelectOne[bool](ctx, "select exists(select 1 from stay_nights where stay_id = ? and date < ?)", stayID, nightDate)
	return !earlier, err
}

func writeNightWithInclusionsTx(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	roomFolioID int64,
	stay models.Stay,
	night models.StayNight,
	nightKey string,
	corrected bool,
) ([]models.FolioLine, error) {
	plan, err := model.Query[models.RatePlan]().WhereEq("property_id", prop.ID).WhereEq("id", night.RatePlanID).First(ctx)
	if err != nil {
		return nil, err
	}
	roomAmt, incPostings, err := prepareNightSplitTx(ctx, prop, stay, night)
	if err != nil {
		return nil, err
	}
	var taxes []models.Tax
	if stay.IsFree() {
		roomAmt = numeric.FromInt(0).Round(2)
	} else {
		taxes, err = PostingTaxesForStay(ctx, prop, stay)
		if err != nil {
			return nil, err
		}
	}
	taxRes, err := access.CalculateTaxes(roomAmt, 1, taxes)
	if err != nil {
		return nil, err
	}
	desc := fmt.Sprintf("Nightly charge · %s", plan.Name)
	if corrected || night.Date != prop.BusinessDate {
		desc += " · night of " + night.Date.Format("2 Jan")
	}
	if corrected {
		desc += ", corrected"
	}
	userID := actorID(actor)
	sourceType := "stay_night"
	charge := models.FolioLine{
		FolioID: roomFolioID, Kind: models.TransactionCharge, Description: desc,
		Quantity: 1, UnitAmount: roomAmt.Round(2), Amount: taxRes.Net.Round(2),
		PostingDate: prop.BusinessDate, ServiceDate: night.Date,
		SourceType: &sourceType, SourceID: new(night.ID), IdempotencyKey: nightKey, UserID: userID,
	}
	if err := model.Create(ctx, &charge); err != nil {
		return nil, err
	}
	taxLines, err := writeNightTaxLines(ctx, prop, stay, roomFolioID, charge.ID, night, nightKey, taxRes.Taxes, userID)
	if err != nil {
		return nil, err
	}
	lines := append([]models.FolioLine{charge}, taxLines...)
	for _, inc := range incPostings {
		incKey := fmt.Sprintf("%s:inc:%d", nightKey, inc.line.InclusionID)
		incLines, err := writeFolioChargeLines(ctx, prop, actor, inc.folioID, "stay_night_inclusion", night.ID,
			&inc.item, inc.item.Name, 1, inc.line.Amount, night.Date, incKey, inc.taxes)
		if err != nil {
			return nil, err
		}
		lines = append(lines, incLines...)
	}
	return lines, nil
}

func prepareNightSplitTx(ctx context.Context, prop *models.Property, stay models.Stay, night models.StayNight) (numeric.Decimal, []preparedInclusionPosting, error) {
	if stay.IsFree() {
		return numeric.MustParse("0.00"), nil, nil
	}
	inclusions, err := inventory.RatePlanInclusions(ctx, prop.ID, night.RatePlanID)
	if err != nil || len(inclusions) == 0 {
		return night.Amount.Round(2), nil, err
	}
	firstNight, err := isFirstStayNight(ctx, stay.ID, night.Date)
	if err != nil {
		return numeric.Decimal{}, nil, err
	}
	split, err := inventory.AllocateInclusions(night.Amount, inclusions, stay.Adults+stay.Children, firstNight)
	if err != nil {
		return numeric.Decimal{}, nil, err
	}
	postings, err := resolveInclusionPostingsTx(ctx, prop, stay, split.Lines)
	if err != nil {
		return numeric.Decimal{}, nil, err
	}
	return split.Room, postings, nil
}

func resolveInclusionPostingsTx(ctx context.Context, prop *models.Property, stay models.Stay, lines []inventory.InclusionLine) ([]preparedInclusionPosting, error) {
	postings := make([]preparedInclusionPosting, 0, len(lines))
	for _, line := range lines {
		item, err := model.Query[models.ChargeItem]().WhereEq("property_id", prop.ID).WhereEq("id", line.ChargeItemID).First(ctx)
		if err != nil {
			return nil, err
		}
		routing, err := itemChargeRoutingKey(ctx, prop.ID, &item)
		if err != nil {
			return nil, err
		}
		folio, err := targetFolioForCharge(ctx, prop, stay, routing)
		if err != nil {
			return nil, err
		}
		if err := requireChargeFolioOpen(ctx, prop.ID, folio); err != nil {
			return nil, err
		}
		taxes, err := TaxesForStayItem(ctx, prop, stay, &item)
		if err != nil {
			return nil, err
		}
		postings = append(postings, preparedInclusionPosting{
			line: line, item: item, folioID: folio.ID, taxes: taxes,
		})
	}
	return postings, nil
}

func scheduledNightRowsWithInclusions(
	ctx context.Context,
	prop *models.Property,
	stay models.Stay,
	night models.StayNight,
	firstNight bool,
	roomTaxes []models.Tax,
) ([]FolioRow, numeric.Decimal) {
	inclusions, err := inventory.RatePlanInclusions(ctx, prop.ID, night.RatePlanID)
	if err != nil || len(inclusions) == 0 || stay.IsFree() {
		return scheduledRowsForNight(night, roomTaxes)
	}
	split, err := inventory.AllocateInclusions(night.Amount, inclusions, stay.Adults+stay.Children, firstNight)
	if err != nil {
		return scheduledRowsForNight(night, roomTaxes)
	}
	roomNight := night
	roomNight.Amount = split.Room
	rows, total := scheduledRowsForNight(roomNight, roomTaxes)
	for _, line := range split.Lines {
		item, err := model.Query[models.ChargeItem]().WhereEq("property_id", prop.ID).WhereEq("id", line.ChargeItemID).First(ctx)
		if err != nil {
			continue
		}
		itemTaxes, err := TaxesForStayItem(ctx, prop, stay, &item)
		if err != nil {
			continue
		}
		taxRes, err := access.CalculateTaxes(line.Amount, 1, itemTaxes)
		if err != nil {
			continue
		}
		rows = append(rows, scheduledChargeRows(fmt.Sprintf("sched-night-%d-inc-%d", night.ID, line.InclusionID), night.Date, item.Name, taxRes)...)
		total = total.Add(taxRes.Gross).Round(2)
	}
	return rows, total
}
