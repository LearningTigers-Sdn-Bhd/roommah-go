package ledger

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/access"
	"app/actions/core"
	"app/models"
)

var (
	ErrNightPriceInvalidStatus = errors.New("only confirmed, checked-in, or checked-out stays can change night prices")
	ErrNightPriceNightsInvalid = errors.New("select at least one valid night belonging to this stay")
	ErrNightPriceAmountInvalid = errors.New("price must be 0.00 or more with at most 2 decimal places")
	ErrNightPriceReasonMissing = errors.New("a reason is required to change a night's price")
)

type NightPriceChangeResult struct {
	Changed   int
	Corrected int
}

func ChangeNightPrice(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	stayID int64,
	nightIDs []int64,
	newPrice numeric.Decimal,
	reason string,
) (NightPriceChangeResult, error) {
	cleanReason := strings.TrimSpace(reason)
	if cleanReason == "" {
		return NightPriceChangeResult{}, ErrNightPriceReasonMissing
	}
	if newPrice.Sign() < 0 || !newPrice.Equal(newPrice.Round(2)) {
		return NightPriceChangeResult{}, ErrNightPriceAmountInvalid
	}
	if len(nightIDs) == 0 {
		return NightPriceChangeResult{}, ErrNightPriceNightsInvalid
	}

	rounded := newPrice.Round(2)
	return db.TransactionValue(ctx, func(ctx context.Context) (NightPriceChangeResult, error) {
		stay, err := LockStay(ctx, prop.ID, stayID)
		if err != nil {
			return NightPriceChangeResult{}, err
		}
		if stay.IsFree() {
			return NightPriceChangeResult{}, ErrFreeStayPrice
		}
		if !stay.Status.HoldsInventory() {
			return NightPriceChangeResult{}, ErrNightPriceInvalidStatus
		}

		nights, err := loadRequestedStayNights(ctx, stay.ID, nightIDs)
		if err != nil {
			return NightPriceChangeResult{}, err
		}

		var res NightPriceChangeResult
		var logNights []map[string]any

		for _, night := range nights {
			entry, changed, corrected, err := ApplyNightPriceChange(ctx, prop, actor, stay, night, rounded, cleanReason)
			if err != nil {
				return NightPriceChangeResult{}, err
			}
			if !changed {
				continue
			}
			res.Changed++
			if corrected {
				res.Corrected++
			}
			logNights = append(logNights, entry)
		}

		if res.Changed > 0 {
			err = core.LogActivity(ctx, new(prop.ID), actor, "reservation.night_price_changed", "stay", stay.ID, map[string]any{
				"reason": cleanReason, "nights": logNights,
			})
			if err != nil {
				return NightPriceChangeResult{}, err
			}
		}

		return res, nil
	})
}

func ApplyNightPriceChange(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	stay models.Stay,
	night models.StayNight,
	rounded numeric.Decimal,
	cleanReason string,
) (map[string]any, bool, bool, error) {
	if night.Amount.Equal(rounded) && night.DiscountAmount.IsZero() {
		return nil, false, false, nil
	}

	charged, err := IsNightPosted(ctx, night.ID)
	if err != nil {
		return nil, false, false, err
	}
	oldAmt := night.Amount.Round(2)

	if _, err := db.Exec(ctx, `
		update stay_nights
		set override_amount = ?, override_reason = ?, discount_amount = 0, amount = ?
		where id = ?
	`, rounded, cleanReason, rounded, night.ID); err != nil {
		return nil, false, false, err
	}
	night.OverrideAmount = &rounded
	night.Amount = rounded

	if charged {
		if err := correctChargedNight(ctx, prop, actor, stay, night); err != nil {
			return nil, false, false, err
		}
	}
	return map[string]any{
		"night_id":   night.ID,
		"date":       night.Date.String(),
		"old_amount": oldAmt.String(),
		"new_amount": rounded.String(),
		"charged":    charged,
	}, true, charged, nil
}

func loadRequestedStayNights(ctx context.Context, stayID int64, nightIDs []int64) ([]models.StayNight, error) {
	allNights, err := model.Query[models.StayNight]().WhereEq("stay_id", stayID).OrderBy("date").Get(ctx)
	if err != nil {
		return nil, err
	}
	byID := make(map[int64]models.StayNight, len(allNights))
	for _, n := range allNights {
		byID[n.ID] = n
	}

	selected := make([]models.StayNight, 0, len(nightIDs))
	seen := map[int64]bool{}
	for _, id := range nightIDs {
		if seen[id] {
			continue
		}
		n, ok := byID[id]
		if !ok {
			return nil, ErrNightPriceNightsInvalid
		}
		seen[id] = true
		selected = append(selected, n)
	}
	return selected, nil
}

func IsNightPosted(ctx context.Context, nightID int64) (bool, error) {
	return db.SelectOne[bool](ctx, "select exists(select 1 from folio_lines where idempotency_key = ?)", fmt.Sprintf("night:%d", nightID))
}

func correctChargedNight(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay, night models.StayNight) error {
	if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
		return err
	}
	posted, _, err := findPostedNight(ctx, prop.ID, stay.ID, night.ID)
	if err != nil {
		return err
	}
	folio, err := db.SelectOne[models.Folio](ctx, "select * from folios where property_id = ? and id = ? for update", prop.ID, posted.Folio.ID)
	if err != nil {
		return err
	}
	if folio.Status != models.FolioOpen {
		return ErrFolioNotOpen
	}

	// Reverse every live (unreversed) top-level charge line belonging to this stay_night.
	liveLines, err := db.Select[models.FolioLine](ctx, `
		select fl.* from folio_lines fl
		where fl.folio_id = ?
		  and fl.source_type = 'stay_night' and fl.source_id = ?
		  and fl.parent_line_id is null and fl.reversal_of_id is null
		  and not exists (select 1 from folio_lines rev where rev.reversal_of_id = fl.id)
		order by fl.id asc
	`, folio.ID, night.ID)
	if err != nil {
		return err
	}
	for _, line := range liveLines {
		if _, err := writeLineReversals(ctx, prop, actor, folio.ID, line); err != nil {
			return err
		}
	}

	priorFixes, err := db.SelectOne[int64](ctx, `
		select count(*) from folio_lines
		where folio_id = ? and idempotency_key like ? and parent_line_id is null and reversal_of_id is null
	`, folio.ID, fmt.Sprintf("night:%d:fix:%%", night.ID))
	if err != nil {
		return err
	}

	fixKey := fmt.Sprintf("night:%d:fix:%d", night.ID, priorFixes+1)
	return writeCorrectedNightLines(ctx, prop, actor, folio.ID, night, fixKey)
}

func writeCorrectedNightLines(ctx context.Context, prop *models.Property, actor *models.User, folioID int64, night models.StayNight, key string) error {
	stay, err := model.Query[models.Stay]().WhereEq("property_id", prop.ID).WhereEq("id", night.StayID).First(ctx)
	if err != nil {
		return err
	}
	taxes, err := TaxesForStay(ctx, prop, stay)
	if err != nil {
		return err
	}
	taxRes, err := access.CalculateTaxes(night.Amount, 1, taxes)
	if err != nil {
		return err
	}
	plan, err := model.Find[models.RatePlan](ctx, night.RatePlanID)
	if err != nil {
		return err
	}

	var userID *int64
	if actor != nil {
		userID = new(actor.ID)
	}

	sourceType := "stay_night"
	desc := fmt.Sprintf("Nightly charge · %s · night of %s, corrected", plan.Name, night.Date.Format("2 Jan"))
	charge := models.FolioLine{
		FolioID: folioID, Kind: models.TransactionCharge, Description: desc,
		Quantity: 1, UnitAmount: night.Amount.Round(2), Amount: taxRes.Net.Round(2),
		PostingDate: prop.BusinessDate, ServiceDate: night.Date,
		SourceType: &sourceType, SourceID: new(night.ID), IdempotencyKey: key, UserID: userID,
	}
	if err := model.Create(ctx, &charge); err != nil {
		return err
	}

	guestTaxIDs, err := guestCollectedTaxIDs(ctx, prop, stay, folioID)
	if err != nil {
		return err
	}
	var unitFolioID int64
	for _, comp := range taxRes.Taxes {
		if comp.Amount.IsZero() && night.Amount.IsZero() {
			continue
		}
		taxFolioID, err := resolveNightTaxFolioID(ctx, prop, stay, folioID, guestTaxIDs, comp.TaxID, &unitFolioID)
		if err != nil {
			return err
		}
		taxLine := models.FolioLine{
			FolioID: taxFolioID, TaxID: new(comp.TaxID), Kind: models.TransactionTax, Description: comp.Name,
			Quantity: 1, UnitAmount: comp.Amount.Round(2), Amount: comp.Amount.Round(2),
			PostingDate: prop.BusinessDate, ServiceDate: night.Date,
			ParentLineID: new(charge.ID), IdempotencyKey: fmt.Sprintf("%s:tax:%d", key, comp.TaxID), UserID: userID,
		}
		if err := model.Create(ctx, &taxLine); err != nil {
			return err
		}
	}

	return nil
}
