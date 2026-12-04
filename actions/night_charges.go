package actions

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var (
	ErrStayNotPostable        = errors.New("cancelled stays cannot receive nightly charges")
	ErrNightNotFound          = errors.New("no unposted night found for this stay")
	ErrNightAfterBusinessDate = errors.New("cannot post a night after the property's current business date")
)

type NightChargeResult struct {
	Folio    models.Folio
	Lines    []models.FolioLine
	Replayed bool
}

func PostNightCharge(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, nightDate *date.Date) (NightChargeResult, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (NightChargeResult, error) {
		if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
			return NightChargeResult{}, err
		}
		stay, err := lockStay(ctx, prop.ID, stayID)
		if err != nil {
			return NightChargeResult{}, err
		}
		if stay.Status == models.StayCancelled {
			return NightChargeResult{}, ErrStayNotPostable
		}

		night, err := resolveNightToPost(ctx, stay.ID, nightDate)
		if err != nil {
			return NightChargeResult{}, err
		}

		if replayed, ok, err := findPostedNight(ctx, prop.ID, stay.ID, night.ID); err != nil || ok {
			return replayed, err
		}
		if night.Date.After(prop.BusinessDate) {
			return NightChargeResult{}, ErrNightAfterBusinessDate
		}

		folio, err := FindOrCreateFolio(ctx, prop, &stay)
		if err != nil {
			return NightChargeResult{}, err
		}
		if folio.Status != models.FolioOpen {
			return NightChargeResult{}, ErrFolioNotOpen
		}

		lines, err := writeNightChargeLines(ctx, prop, actor, folio.ID, stay, night)
		if err != nil {
			return NightChargeResult{}, err
		}

		return NightChargeResult{Folio: folio, Lines: lines, Replayed: false}, nil
	})
}

func AdvanceBusinessDate(ctx context.Context, prop *models.Property) (models.Property, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Property, error) {
		locked, err := db.SelectOne[models.Property](ctx, "select * from properties where id = ? for update", prop.ID)
		if err != nil {
			return models.Property{}, err
		}

		bd, err := ensureCurrentBusinessDateTx(ctx, &locked)
		if err != nil {
			return models.Property{}, err
		}
		now := date.Now(ctx)
		bd.Status = models.BusinessDateClosed
		bd.ClosedAt = &now
		if err := model.Save(ctx, &bd); err != nil {
			return models.Property{}, err
		}

		nextDate := locked.BusinessDate.AddDays(1)
		nextBD := models.BusinessDate{PropertyID: locked.ID, Date: nextDate, Status: models.BusinessDateOpen, OpenedAt: now}
		if err := model.Create(ctx, &nextBD); err != nil {
			return models.Property{}, err
		}

		locked.BusinessDate = nextDate
		if err := model.Save(ctx, &locked); err != nil {
			return models.Property{}, err
		}

		return locked, nil
	})
}

func lockStay(ctx context.Context, propertyID, stayID int64) (models.Stay, error) {
	return db.SelectOne[models.Stay](
		ctx,
		"select * from stays where id = ? and property_id = ? for update",
		stayID, propertyID,
	)
}

func resolveNightToPost(ctx context.Context, stayID int64, nightDate *date.Date) (models.StayNight, error) {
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

	night, err := db.SelectOne[models.StayNight](ctx, `
		select sn.*
		from stay_nights sn
		where sn.stay_id = ?
			and not exists (
				select 1 from folio_lines fl where fl.idempotency_key = 'night:' || sn.id
			)
		order by sn.date asc
		limit 1
	`, stayID)
	if db.IsNotFound(err) {
		return models.StayNight{}, ErrNightNotFound
	}

	return night, err
}

func findPostedNight(ctx context.Context, propertyID, stayID, nightID int64) (NightChargeResult, bool, error) {
	key := fmt.Sprintf("night:%d", nightID)
	line, err := model.Query[models.FolioLine]().WhereEq("idempotency_key", key).First(ctx)
	if db.IsNotFound(err) {
		return NightChargeResult{}, false, nil
	}
	if err != nil {
		return NightChargeResult{}, false, err
	}

	folio, err := model.Query[models.Folio]().WhereEq("id", line.FolioID).WhereEq("property_id", propertyID).WhereEq("stay_id", stayID).First(ctx)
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
	taxes, err := model.Query[models.Tax]().WhereEq("property_id", prop.ID).WhereEq("enabled", true).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}

	taxRes, err := CalculateTaxes(night.Amount, 1, taxes)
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

	lines := []models.FolioLine{charge}
	for _, comp := range taxRes.Taxes {
		taxLine := models.FolioLine{
			FolioID:        folioID,
			Kind:           models.TransactionTax,
			Description:    comp.Name,
			Quantity:       1,
			UnitAmount:     comp.Amount.Round(2),
			Amount:         comp.Amount.Round(2),
			PostingDate:    prop.BusinessDate,
			ServiceDate:    night.Date,
			ParentLineID:   new(charge.ID),
			IdempotencyKey: fmt.Sprintf("%s:tax:%d", nightKey, comp.TaxID),
			UserID:         userID,
		}
		if err := model.Create(ctx, &taxLine); err != nil {
			return nil, err
		}
		lines = append(lines, taxLine)
	}

	return lines, nil
}
