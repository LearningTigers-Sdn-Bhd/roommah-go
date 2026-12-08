package ledger

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/access"
	"app/models"
)

var (
	ErrStayNotPostable        = errors.New("cancelled stays cannot receive nightly charges")
	ErrNightNotFound          = errors.New("no unposted night found for this stay")
	ErrNightAfterBusinessDate = errors.New("cannot post a night after the property's current business date")
	ErrNightBeforeGoLive      = errors.New("nights before the property's go-live date cannot be charged")
)

type NightChargeResult struct {
	Folio    models.Folio
	Lines    []models.FolioLine
	Replayed bool
}

func PostNightCharge(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, nightDate *date.Date) (NightChargeResult, error) {
	return postNightCharge(ctx, prop, actor, stayID, nightDate, false)
}

func postNightChargeForAudit(ctx context.Context, prop *models.Property, stayID int64, nightDate *date.Date) (NightChargeResult, error) {
	return postNightCharge(ctx, prop, nil, stayID, nightDate, true)
}

func postNightCharge(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, nightDate *date.Date, duringAudit bool) (NightChargeResult, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (NightChargeResult, error) {
		if duringAudit {
			if err := EnsureBusinessDateNotClosed(ctx, prop.ID, prop.BusinessDate); err != nil {
				return NightChargeResult{}, err
			}
		} else {
			if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
				return NightChargeResult{}, err
			}
		}
		stay, err := LockStay(ctx, prop.ID, stayID)
		if err != nil {
			return NightChargeResult{}, err
		}
		if stay.Status == models.StayCancelled {
			return NightChargeResult{}, ErrStayNotPostable
		}

		floorDate, err := propertyServiceDateFloorTx(ctx, prop)
		if err != nil {
			return NightChargeResult{}, err
		}
		night, err := resolveNightToPost(ctx, stay.ID, nightDate, floorDate)
		if err != nil {
			return NightChargeResult{}, err
		}

		if replayed, ok, err := findPostedNight(ctx, prop.ID, stay.ID, night.ID); err != nil || ok {
			return replayed, err
		}
		if night.Date.After(prop.BusinessDate) {
			return NightChargeResult{}, ErrNightAfterBusinessDate
		}
		if floorDate != nil && night.Date.Before(*floorDate) {
			return NightChargeResult{}, ErrNightBeforeGoLive
		}

		target, err := nightlyChargeRoutingKey(ctx, prop.ID)
		if err != nil {
			return NightChargeResult{}, err
		}
		folio, err := targetFolioForCharge(ctx, prop, stay, target)
		if err != nil {
			return NightChargeResult{}, err
		}
		if err := requireChargeFolioOpen(ctx, prop.ID, folio); err != nil {
			return NightChargeResult{}, err
		}

		lines, err := writeNightChargeLines(ctx, prop, actor, folio.ID, stay, night)
		if err != nil {
			return NightChargeResult{}, err
		}

		return NightChargeResult{Folio: folio, Lines: lines, Replayed: false}, nil
	})
}

func LockStay(ctx context.Context, propertyID, stayID int64) (models.Stay, error) {
	return db.SelectOne[models.Stay](
		ctx,
		"select * from stays where id = ? and property_id = ? for update",
		stayID, propertyID,
	)
}

func resolveNightToPost(ctx context.Context, stayID int64, nightDate *date.Date, floorDate *date.Date) (models.StayNight, error) {
	if nightDate != nil {
		night, err := model.Query[models.StayNight]().
			WhereEq("stay_id", stayID).
			WhereEq("date", *nightDate).
			First(ctx)
		if db.IsNotFound(err) {
			return models.StayNight{}, ErrNightNotFound
		}
		return night, err
	}

	var night models.StayNight
	var err error
	if floorDate != nil {
		night, err = db.SelectOne[models.StayNight](ctx, `
			select sn.* from stay_nights sn
			where sn.stay_id = ? and sn.date >= ?
				and not exists (select 1 from folio_lines fl where fl.idempotency_key = 'night:' || sn.id)
			order by sn.date asc limit 1
		`, stayID, *floorDate)
	} else {
		night, err = db.SelectOne[models.StayNight](ctx, `
			select sn.* from stay_nights sn
			where sn.stay_id = ?
				and not exists (select 1 from folio_lines fl where fl.idempotency_key = 'night:' || sn.id)
			order by sn.date asc limit 1
		`, stayID)
	}
	if db.IsNotFound(err) {
		return models.StayNight{}, ErrNightNotFound
	}
	return night, err
}

func findPostedNight(ctx context.Context, propertyID, stayID, nightID int64) (NightChargeResult, bool, error) {
	key := fmt.Sprintf("night:%d", nightID)
	line, err := db.SelectOne[models.FolioLine](ctx, `
		select l.* from folio_lines l join folios f on f.id = l.folio_id
		join stay_nights n on n.id = l.source_id and l.source_type = 'stay_night'
		join stays s on s.id = n.stay_id and s.property_id = f.property_id
		where f.property_id = ? and s.id = ? and l.idempotency_key = ?
	`, propertyID, stayID, key)
	if db.IsNotFound(err) {
		return NightChargeResult{}, false, nil
	}
	if err != nil {
		return NightChargeResult{}, false, err
	}

	folio, err := model.Query[models.Folio]().WhereEq("id", line.FolioID).WhereEq("property_id", propertyID).First(ctx)
	if err != nil {
		return NightChargeResult{}, false, err
	}

	children, err := model.Query[models.FolioLine]().WhereEq("parent_line_id", line.ID).OrderBy("id").Get(ctx)
	if err != nil {
		return NightChargeResult{}, false, err
	}

	lines := append([]models.FolioLine{line}, children...)
	return NightChargeResult{Folio: folio, Lines: lines, Replayed: true}, true, nil
}

func writeNightChargeLines(ctx context.Context, prop *models.Property, actor *models.User, folioID int64, stay models.Stay, night models.StayNight) ([]models.FolioLine, error) {
	taxes, err := TaxesForStay(ctx, prop, stay)
	if err != nil {
		return nil, err
	}

	if stay.IsFree() {
		night.Amount = numeric.FromInt(0).Round(2)
		taxes = nil
	}
	taxRes, err := access.CalculateTaxes(night.Amount, 1, taxes)
	if err != nil {
		return nil, err
	}

	plan, err := model.Find[models.RatePlan](ctx, night.RatePlanID)
	if err != nil {
		return nil, err
	}

	var userID *int64
	if actor != nil {
		userID = new(actor.ID)
	}

	sourceType := "stay_night"
	nightKey := fmt.Sprintf("night:%d", night.ID)
	charge := models.FolioLine{
		FolioID:        folioID,
		Kind:           models.TransactionCharge,
		Description:    fmt.Sprintf("Nightly charge · %s", plan.Name),
		Quantity:       1,
		UnitAmount:     night.Amount.Round(2),
		Amount:         taxRes.Net.Round(2),
		PostingDate:    prop.BusinessDate,
		ServiceDate:    night.Date,
		SourceType:     &sourceType,
		SourceID:       new(night.ID),
		IdempotencyKey: nightKey,
		UserID:         userID,
	}
	if err := model.Create(ctx, &charge); err != nil {
		return nil, err
	}
	taxLines, err := writeNightTaxLines(ctx, prop, stay, folioID, charge.ID, night, nightKey, taxRes.Taxes, userID)
	if err != nil {
		return nil, err
	}
	return append([]models.FolioLine{charge}, taxLines...), nil
}

func writeNightTaxLines(
	ctx context.Context,
	prop *models.Property,
	stay models.Stay,
	folioID, chargeID int64,
	night models.StayNight,
	nightKey string,
	comps []access.TaxComponent,
	userID *int64,
) ([]models.FolioLine, error) {
	guestTaxIDs, err := guestCollectedTaxIDs(ctx, prop, stay, folioID)
	if err != nil {
		return nil, err
	}
	var unitFolioID int64
	lines := make([]models.FolioLine, 0, len(comps))
	for _, comp := range comps {
		taxFolioID, err := resolveNightTaxFolioID(ctx, prop, stay, folioID, guestTaxIDs, comp.TaxID, &unitFolioID)
		if err != nil {
			return nil, err
		}
		taxLine := models.FolioLine{
			FolioID: taxFolioID, TaxID: new(comp.TaxID), Kind: models.TransactionTax, Description: comp.Name,
			Quantity: 1, UnitAmount: comp.Amount.Round(2), Amount: comp.Amount.Round(2),
			PostingDate: prop.BusinessDate, ServiceDate: night.Date,
			ParentLineID: new(chargeID), IdempotencyKey: fmt.Sprintf("%s:tax:%d", nightKey, comp.TaxID), UserID: userID,
		}
		if err := model.Create(ctx, &taxLine); err != nil {
			return nil, err
		}
		lines = append(lines, taxLine)
	}
	return lines, nil
}
