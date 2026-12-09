package ledger

import (
	"context"
	"errors"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

var (
	ErrStayNotWaivable  = errors.New("Only a confirmed, checked-in or checked-out stay can have a tax waived.")
	ErrWaiverTaxes      = errors.New("Choose taxes that can be waived and that apply to this guest.")
	ErrTaxAlreadyWaived = errors.New("This tax is already waived for this stay.")
	ErrWaiverNotFound   = errors.New("This tax is not waived for this stay.")
	ErrWaiverPaidTo     = errors.New("Name who collected the tax, and give a reference.")
)

type TaxWaiverInput struct {
	TaxIDs    []int64
	Reason    models.TaxWaiverReason
	PaidTo    *string
	Reference string
}

// WaiveStayTax stops charging taxes on a stay's nights because someone else collected them, and reverses the live
// tax lines already posted on its nights. Add-ons and fees keep their tax.
func WaiveStayTax(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, input TaxWaiverInput) (int, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (int, error) {
		stay, err := LockStay(ctx, prop.ID, stayID)
		if err != nil {
			return 0, err
		}
		return waiveStayTaxTx(ctx, prop, actor, stay, input)
	})
}

func waiveStayTaxTx(ctx context.Context, prop *models.Property, actor *models.User, stay models.Stay, input TaxWaiverInput) (int, error) {
	paidTo, err := checkWaiverInput(&input)
	if err != nil {
		return 0, err
	}
	if !slices.Contains([]models.StayStatus{models.StayConfirmed, models.StayCheckedIn, models.StayCheckedOut}, stay.Status) {
		return 0, ErrStayNotWaivable
	}
	if _, err := waivableTaxes(ctx, prop, stay, input.TaxIDs); err != nil {
		return 0, err
	}
	lines, err := liveNightTaxLines(ctx, stay.ID, input.TaxIDs)
	if err != nil {
		return 0, err
	}
	if err := lockOpenLineFolios(ctx, prop, lines); err != nil {
		return 0, err
	}
	for _, taxID := range input.TaxIDs {
		waiver := models.StayTaxWaiver{PropertyID: prop.ID, StayID: stay.ID, TaxID: taxID, Reason: input.Reason,
			PaidTo: paidTo, Reference: input.Reference, UserID: actorID(actor)}
		if err := model.Create(ctx, &waiver); err != nil {
			return 0, err
		}
	}
	for _, line := range lines {
		if _, err := writeLineReversals(ctx, prop, actor, line.FolioID, line); err != nil {
			return 0, err
		}
	}
	return len(lines), core.LogActivity(ctx, &prop.ID, actor, "stay.tax_waived", "stay", stay.ID, map[string]any{
		"tax_ids": input.TaxIDs, "reason": input.Reason, "paid_to": paidTo, "reference": input.Reference, "reversed_lines": len(lines),
	})
}

func checkWaiverInput(input *TaxWaiverInput) (*string, error) {
	input.TaxIDs = slices.Compact(slices.Sorted(slices.Values(input.TaxIDs)))
	input.Reference = strings.TrimSpace(input.Reference)
	if len(input.TaxIDs) == 0 {
		return nil, ErrWaiverTaxes
	}
	if !input.Reason.Valid() || input.Reference == "" {
		return nil, ErrWaiverPaidTo
	}
	if input.Reason != models.TaxPaidElsewhere {
		return nil, nil
	}
	if input.PaidTo == nil || strings.TrimSpace(*input.PaidTo) == "" {
		return nil, ErrWaiverPaidTo
	}
	return new(strings.TrimSpace(*input.PaidTo)), nil
}

// waivableTaxes refuses a tax of another property, one that cannot be waived, a foreign-only tax for a domestic
// guest, and one the stay already has waived.
func waivableTaxes(ctx context.Context, prop *models.Property, stay models.Stay, taxIDs []int64) ([]models.Tax, error) {
	taxes, err := db.Select[models.Tax](ctx, "select * from taxes where property_id = ? and id = any(?) and can_be_waived order by id", prop.ID, taxIDs)
	if err != nil {
		return nil, err
	}
	applicable, err := waivableGuestTaxes(ctx, prop, stay, slices.Clone(taxes))
	if err != nil {
		return nil, err
	}
	if len(taxes) != len(taxIDs) || len(applicable) != len(taxIDs) {
		return nil, ErrWaiverTaxes
	}
	waived, err := db.SelectOne[bool](ctx, "select exists(select 1 from stay_tax_waivers where stay_id = ? and tax_id = any(?))", stay.ID, taxIDs)
	if err == nil && waived {
		return nil, ErrTaxAlreadyWaived
	}
	return taxes, err
}

func liveNightTaxLines(ctx context.Context, stayID int64, taxIDs []int64) ([]models.FolioLine, error) {
	return db.Select[models.FolioLine](ctx, `select t.* from folio_lines t join folio_lines c on c.id = t.parent_line_id
		join stay_nights n on c.source_type = 'stay_night' and c.source_id = n.id
		where n.stay_id = ? and t.kind = 'tax' and t.tax_id = any(?) and t.reversal_of_id is null
		and not exists (select 1 from folio_lines r where r.reversal_of_id = t.id) order by t.id`, stayID, taxIDs)
}

func lockOpenLineFolios(ctx context.Context, prop *models.Property, lines []models.FolioLine) error {
	if len(lines) == 0 {
		return nil
	}
	ids := make([]int64, 0, len(lines))
	for _, line := range lines {
		ids = append(ids, line.FolioID)
	}
	closed, err := db.SelectOne[bool](ctx, `select coalesce(bool_or(status <> 'open'), false) from
		(select status from folios where property_id = ? and id = any(?) order by id for update) f`, prop.ID, ids)
	if err != nil {
		return err
	}
	if closed {
		return ErrFolioNotOpen
	}
	return EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate)
}

// RemoveStayTaxWaiver charges the tax again on nights not posted yet. Lines reversed by the waiver stay reversed.
func RemoveStayTaxWaiver(ctx context.Context, prop *models.Property, actor *models.User, stayID, taxID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := LockStay(ctx, prop.ID, stayID); err != nil {
			return err
		}
		res, err := db.Exec(ctx, "delete from stay_tax_waivers where property_id = ? and stay_id = ? and tax_id = ?", prop.ID, stayID, taxID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrWaiverNotFound
		}
		return core.LogActivity(ctx, &prop.ID, actor, "stay.tax_waiver_removed", "stay", stayID, map[string]any{"tax_id": taxID})
	})
}

func withoutWaivedTaxes(ctx context.Context, stayID int64, taxes []models.Tax) ([]models.Tax, error) {
	waived, err := db.Select[int64](ctx, "select tax_id from stay_tax_waivers where stay_id = ?", stayID)
	if err != nil || len(waived) == 0 {
		return taxes, err
	}
	return slices.DeleteFunc(taxes, func(tax models.Tax) bool { return slices.Contains(waived, tax.ID) }), nil
}

func actorID(actor *models.User) *int64 {
	if actor == nil {
		return nil
	}
	return new(actor.ID)
}
