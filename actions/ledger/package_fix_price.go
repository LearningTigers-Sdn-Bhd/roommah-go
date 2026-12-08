package ledger

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/actions/inventory"
	"app/models"
)

var (
	ErrExceptionNotRetried     = errors.New("exception_not_retried")
	ErrNotPackageNight         = errors.New("not_package_night")
	ErrFixPricePermission      = errors.New("Correcting charged nights needs the Change price permission.")
	ErrFixPriceBelowInclusions = errors.New("package_below_inclusions")
)

type FixPackageNightRow struct {
	NightID   int64  `json:"nightId"`
	Date      string `json:"date"`
	OldAmount string `json:"oldAmount"`
	NewAmount string `json:"newAmount"`
	Charged   bool   `json:"charged"`
}

type FixPackagePricePreview struct {
	Title         string               `json:"title"`
	Total         string               `json:"total"`
	WholeStay     bool                 `json:"wholeStay"`
	BlockedReason *string              `json:"blockedReason"`
	Nights        []FixPackageNightRow `json:"nights"`
	ChargedNights []FixPackageNightRow `json:"chargedNights"`
}

type fixPackagePlan struct {
	exception     models.NightAuditException
	stay          models.Stay
	plan          models.RatePlan
	unitName      string
	auditDate     date.Date
	wholeStay     bool
	total         numeric.Decimal
	updates       []fixNightUpdate
	chargedUnkept []FixPackageNightRow
}

type fixNightUpdate struct {
	night     models.StayNight
	newAmount numeric.Decimal
	newBase   numeric.Decimal
	newExtra  numeric.Decimal
	charged   bool
}

func PreviewFixPackageNightPrice(ctx context.Context, prop *models.Property, exceptionID int64, canChangePrice bool) (FixPackagePricePreview, error) {
	fp, err := buildFixPackagePlan(ctx, prop, exceptionID)
	if err != nil {
		return FixPackagePricePreview{}, err
	}
	var blocked *string
	if fp.wholeStay && !canChangePrice {
		msg := ErrFixPricePermission.Error()
		blocked = &msg
	}
	rows := make([]FixPackageNightRow, len(fp.updates))
	for i, u := range fp.updates {
		rows[i] = FixPackageNightRow{
			NightID: u.night.ID, Date: u.night.Date.String(),
			OldAmount: u.night.Amount.Round(2).String(), NewAmount: u.newAmount.Round(2).String(), Charged: u.charged,
		}
	}
	return FixPackagePricePreview{
		Title:         fmt.Sprintf("Fix package price · %s · %s", fp.unitName, fp.plan.Name),
		Total:         fp.total.Round(2).String(),
		WholeStay:     fp.wholeStay,
		BlockedReason: blocked,
		Nights:        rows,
		ChargedNights: fp.chargedUnkept,
	}, nil
}

func FixPackageNightPrice(ctx context.Context, prop *models.Property, actor *models.User, exceptionID int64, canChangePrice bool) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		ex, err := db.SelectOne[models.NightAuditException](ctx, `
			select * from night_audit_exceptions where property_id = ? and id = ? for update
		`, prop.ID, exceptionID)
		if err != nil {
			return err
		}
		if ex.ResolvedAt != nil || ex.StayID == nil {
			return ErrExceptionNotRetried
		}
		if _, err := LockStay(ctx, prop.ID, *ex.StayID); err != nil {
			return err
		}
		fp, err := buildFixPackagePlan(ctx, prop, exceptionID)
		if err != nil {
			return err
		}
		if fp.wholeStay && !canChangePrice {
			return ErrFixPricePermission
		}
		logNights, err := applyFixPackageUpdatesTx(ctx, prop, actor, fp)
		if err != nil {
			return err
		}
		if err := postFixedNightTx(ctx, prop, actor, fp.stay, fp.auditDate); err != nil {
			return err
		}
		now := date.Now(ctx)
		if _, err := db.Exec(ctx, "update night_audit_exceptions set resolved_at = ?, resolved_by = ?, updated_at = ? where id = ? and property_id = ?",
			now, actorID(actor), now, fp.exception.ID, prop.ID); err != nil {
			return err
		}
		return core.LogActivity(ctx, new(prop.ID), actor, "reservation.package_nights_respread", "stay", fp.stay.ID, map[string]any{
			"exception_id": fp.exception.ID, "whole_stay": fp.wholeStay, "nights": logNights,
		})
	})
}

func buildFixPackagePlan(ctx context.Context, prop *models.Property, exceptionID int64) (fixPackagePlan, error) {
	ex, err := model.Query[models.NightAuditException]().WhereEq("property_id", prop.ID).WhereEq("id", exceptionID).First(ctx)
	if err != nil {
		return fixPackagePlan{}, err
	}
	if ex.ResolvedAt != nil || ex.Type != "room_charge" || ex.StayID == nil {
		return fixPackagePlan{}, ErrExceptionNotRetried
	}
	if ex.Message != inventory.ErrInclusionExceedsNightAmount.Error() {
		return fixPackagePlan{}, ErrNotPackageNight
	}
	stay, err := model.Query[models.Stay]().WhereEq("property_id", prop.ID).WhereEq("id", *ex.StayID).With("unit").First(ctx)
	if err != nil {
		return fixPackagePlan{}, err
	}
	plan, err := model.Query[models.RatePlan]().WhereEq("property_id", prop.ID).WhereEq("id", stay.RatePlanID).First(ctx)
	if err != nil {
		return fixPackagePlan{}, err
	}
	if !plan.IsPackage() || plan.IsDayPackage() {
		return fixPackagePlan{}, ErrNotPackageNight
	}
	auditDate, err := db.SelectOne[date.Date](ctx, `
		select bd.date from night_audits na join business_dates bd on bd.id = na.business_date_id where na.property_id = ? and na.id = ?
	`, prop.ID, ex.NightAuditID)
	if err != nil {
		return fixPackagePlan{}, err
	}
	return computeFixPackageSplit(ctx, prop, ex, stay, plan, auditDate)
}

func computeFixPackageSplit(ctx context.Context, prop *models.Property, ex models.NightAuditException, stay models.Stay, plan models.RatePlan, auditDate date.Date) (fixPackagePlan, error) {
	nights, err := model.Query[models.StayNight]().WhereEq("stay_id", stay.ID).OrderBy("date").Get(ctx)
	if err != nil {
		return fixPackagePlan{}, err
	}
	inclusions, err := inventory.RatePlanInclusions(ctx, prop.ID, plan.ID)
	if err != nil {
		return fixPackagePlan{}, err
	}
	if !slices.ContainsFunc(nights, func(n models.StayNight) bool { return n.RatePlanID == plan.ID && n.Date == auditDate }) {
		return fixPackagePlan{}, ErrNotPackageNight
	}
	guests := stay.Adults + stay.Children
	var uncharged, charged []models.StayNight
	var unchargedFirst []bool
	for i, n := range nights {
		if n.RatePlanID != plan.ID {
			continue
		}
		posted, err := IsNightPosted(ctx, n.ID)
		if err != nil {
			return fixPackagePlan{}, err
		}
		if posted {
			charged = append(charged, n)
		} else {
			uncharged = append(uncharged, n)
			unchargedFirst = append(unchargedFirst, i == 0)
		}
	}
	unitName := "Unit"
	if stay.Unit != nil {
		unitName = stay.Unit.Name
	}
	packageNights := slices.DeleteFunc(nights, func(n models.StayNight) bool { return n.RatePlanID != plan.ID })
	totalStay := sumStayNights(packageNights)
	unchargedTotal := sumStayNights(uncharged)
	if spread, err := inventory.SpreadByInclusions(unchargedTotal, unchargedFirst, inclusions, guests); err == nil {
		chargedRows := make([]FixPackageNightRow, len(charged))
		for i, c := range charged {
			amt := c.Amount.Round(2).String()
			chargedRows[i] = FixPackageNightRow{NightID: c.ID, Date: c.Date.String(), OldAmount: amt, NewAmount: amt, Charged: true}
		}
		return fixPackagePlan{
			exception: ex, stay: stay, plan: plan, unitName: unitName, auditDate: auditDate,
			wholeStay: false, total: totalStay,
			updates:       buildFixUpdates(uncharged, spread, nil),
			chargedUnkept: chargedRows,
		}, nil
	}
	allFirst := make([]bool, len(packageNights))
	if len(allFirst) > 0 {
		allFirst[0] = packageNights[0].Date == stay.ArrivalDate
	}
	spread, err := inventory.SpreadByInclusions(totalStay, allFirst, inclusions, guests)
	if err != nil {
		return fixPackagePlan{}, fmt.Errorf("%w: The package price left (%s %s) cannot cover these nights' inclusions. Change the price with Change price.",
			ErrFixPriceBelowInclusions, prop.Currency, totalStay.Round(2).String())
	}
	chargedMap := make(map[int64]bool, len(charged))
	for _, c := range charged {
		chargedMap[c.ID] = true
	}
	return fixPackagePlan{
		exception: ex, stay: stay, plan: plan, unitName: unitName, auditDate: auditDate,
		wholeStay: true, total: totalStay,
		updates:       buildFixUpdates(packageNights, spread, chargedMap),
		chargedUnkept: []FixPackageNightRow{},
	}, nil
}

func buildFixUpdates(nights []models.StayNight, spread []numeric.Decimal, charged map[int64]bool) []fixNightUpdate {
	extraTotal := numeric.MustParse("0.00")
	for _, n := range nights {
		extraTotal = extraTotal.Add(n.ExtraAmount).Round(2)
	}
	extras := make([]numeric.Decimal, len(nights))
	if !extraTotal.IsZero() {
		extras = core.AllocateDecimalByWeights(extraTotal, spread)
	} else {
		zero := numeric.MustParse("0.00")
		for i := range extras {
			extras[i] = zero
		}
	}
	updates := make([]fixNightUpdate, len(nights))
	for i, n := range nights {
		updates[i] = fixNightUpdate{
			night: n, newAmount: spread[i],
			newBase:  spread[i].Sub(extras[i]).Round(2),
			newExtra: extras[i],
			charged:  charged != nil && charged[n.ID],
		}
	}
	return updates
}

func applyFixPackageUpdatesTx(ctx context.Context, prop *models.Property, actor *models.User, fp fixPackagePlan) ([]map[string]any, error) {
	logNights := make([]map[string]any, 0, len(fp.updates))
	for _, u := range fp.updates {
		if u.charged {
			entry, changed, _, err := ApplyNightPriceChange(ctx, prop, actor, fp.stay, u.night, u.newAmount, "Package price respread")
			if err != nil {
				return nil, err
			}
			if changed {
				if err := core.LogActivity(ctx, new(prop.ID), actor, "reservation.night_price_changed", "stay", fp.stay.ID, map[string]any{
					"reason": "Package price respread", "nights": []map[string]any{entry},
				}); err != nil {
					return nil, err
				}
			}
		} else {
			var ov *numeric.Decimal
			if u.night.OverrideAmount != nil {
				ov = new(u.newAmount)
			}
			if _, err := db.Exec(ctx, `
				update stay_nights set base_amount = ?, extra_amount = ?, amount = ?, override_amount = ? where id = ?
			`, u.newBase, u.newExtra, u.newAmount, ov, u.night.ID); err != nil {
				return nil, err
			}
		}
		logNights = append(logNights, map[string]any{
			"night_id": u.night.ID, "date": u.night.Date.String(),
			"old_amount": u.night.Amount.Round(2).String(), "new_amount": u.newAmount.Round(2).String(),
		})
	}
	return logNights, nil
}

func postFixedNightTx(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay, nightDate date.Date) error {
	if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
		return err
	}
	night, err := model.Query[models.StayNight]().WhereEq("stay_id", stay.ID).WhereEq("date", nightDate).First(ctx)
	if err != nil {
		return err
	}
	if _, ok, err := findPostedNight(ctx, prop.ID, stay.ID, night.ID); err != nil || ok {
		return err
	}
	target, err := nightlyChargeRoutingKey(ctx, prop.ID)
	if err != nil {
		return err
	}
	folio, err := targetFolioForCharge(ctx, prop, stay, target)
	if err != nil {
		return err
	}
	if err := requireChargeFolioOpen(ctx, prop.ID, folio); err != nil {
		return err
	}
	_, err = writeNightChargeLines(ctx, prop, actor, folio.ID, stay, night)
	return err
}
