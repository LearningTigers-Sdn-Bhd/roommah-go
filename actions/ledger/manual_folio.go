package ledger

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

const maxManualBatchRows = 100

var (
	ErrManualBatchEmpty        = errors.New("add at least one line before posting")
	ErrManualBatchTooManyRows  = errors.New("a manual batch can post at most 100 lines at once")
	ErrManualReasonRequired    = errors.New("choose a reason or provide details (up to 500 characters)")
	ErrManualUnitRequired      = errors.New("choose a unit for charges on a master or third-party folio")
	ErrManualBatchKeyMismatch  = errors.New("this batch key belongs to another reservation")
	ErrManualRowTypeInvalid    = errors.New("row type must be charge, payment, or refund")
	ErrDepositOnUnitOnly       = errors.New("security deposits can only be recorded on a unit folio")
	ErrPurposeNotOffered       = errors.New("a third-party folio only accepts settlement payments")
	ErrServiceDateBeforeGoLive = errors.New("service date cannot be before the property's first business date")
)

type ManualBatchRowType string

const (
	ManualRowCharge  ManualBatchRowType = "charge"
	ManualRowPayment ManualBatchRowType = "payment"
	ManualRowRefund  ManualBatchRowType = "refund"
)

type ManualBatchRowInput struct {
	Key             string                `json:"key"`
	Type            ManualBatchRowType    `json:"type"`
	FolioID         *int64                `json:"folio_id"`
	StayID          *int64                `json:"stay_id"`
	ServiceDate     date.Date             `json:"service_date"`
	ChargeItemID    *int64                `json:"charge_item_id"`
	Description     string                `json:"description"`
	Quantity        int                   `json:"quantity"`
	Amount          numeric.Decimal       `json:"amount"`
	TaxIDs          []int64               `json:"tax_ids"`
	OverrideTaxes   bool                  `json:"override_taxes"`
	PaymentMethodID *int64                `json:"payment_method_id"`
	Purpose         models.PaymentPurpose `json:"purpose"`
	PaymentID       *int64                `json:"payment_id"`
	Reference       *string               `json:"reference"`
}

type ManualBatchInput struct {
	ReasonOption   models.ManualFolioReason
	ReasonDetails  string
	Reason         string
	Rows           []ManualBatchRowInput
	CloseFolio     bool
	IdempotencyKey string
}

type ManualBatchResult struct {
	Batch    models.FolioManualBatch
	Closed   bool
	Replayed bool
}

// PostManualBatch posts manual charge, payment and refund rows across one stay or group in one atomic transaction.
func PostManualBatch(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, input ManualBatchInput) (ManualBatchResult, error) {
	reason := models.ResolveManualReasonText(input.ReasonOption, input.ReasonDetails, input.Reason)
	if reason == "" || len([]rune(reason)) > 500 {
		return ManualBatchResult{}, ErrManualReasonRequired
	}
	if len(input.Rows) == 0 {
		return ManualBatchResult{}, ErrManualBatchEmpty
	}
	if len(input.Rows) > maxManualBatchRows {
		return ManualBatchResult{}, ErrManualBatchTooManyRows
	}
	key := strings.TrimSpace(input.IdempotencyKey)
	if key == "" {
		key = "batch:" + core.RandomHexToken(12)
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (ManualBatchResult, error) {
		return postManualBatchTx(ctx, prop, actor, stayID, reason, key, input)
	})
}

func postManualBatchTx(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, reason, key string, input ManualBatchInput) (ManualBatchResult, error) {
	if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
		return ManualBatchResult{}, err
	}
	stay, err := LockStay(ctx, prop.ID, stayID)
	if err != nil {
		return ManualBatchResult{}, err
	}
	primaryFolio, err := FindOrCreateFolio(ctx, prop, &stay)
	if err != nil {
		return ManualBatchResult{}, err
	}
	folios, staysByID, err := lockManualBatchFoliosTx(ctx, prop.ID, stay, primaryFolio, input.Rows)
	if err != nil {
		return ManualBatchResult{}, err
	}
	if existing, ok, err := findReplayedManualBatchTx(ctx, prop.ID, folios, key); err != nil || ok {
		return existing, err
	}
	batch := models.FolioManualBatch{
		PropertyID: prop.ID, FolioID: primaryFolio.ID, Reason: reason,
		IdempotencyKey: key, UserID: actorID(actor),
	}
	if err := model.Create(ctx, &batch); err != nil {
		return ManualBatchResult{}, err
	}
	floorDate, err := propertyServiceDateFloorTx(ctx, prop)
	if err != nil {
		return ManualBatchResult{}, err
	}
	for i, row := range input.Rows {
		if err := postManualRowTx(ctx, prop, actor, folios, staysByID, primaryFolio.ID, batch, floorDate, i, row); err != nil {
			return ManualBatchResult{}, fmt.Errorf("row %d: %w", i+1, err)
		}
	}
	closed := false
	if input.CloseFolio {
		fresh, err := model.Find[models.Folio](ctx, primaryFolio.ID)
		if err != nil {
			return ManualBatchResult{}, err
		}
		if fresh.Status == models.FolioClosed {
			closed = true
		} else {
			if _, err := closeLockedFolioTx(ctx, prop, actor, fresh); err != nil {
				return ManualBatchResult{}, err
			}
			closed = true
		}
	}
	err = core.LogActivity(ctx, new(prop.ID), actor, "folio.manual_batch_posted", "folio", primaryFolio.ID, map[string]any{
		"manual_batch_id": batch.ID, "reason": batch.Reason, "lines": len(input.Rows), "closed": closed,
	})
	return ManualBatchResult{Batch: batch, Closed: closed}, err
}

func lockManualBatchFoliosTx(ctx context.Context, propertyID int64, stay models.Stay, primary models.Folio, rows []ManualBatchRowInput) (map[int64]models.Folio, map[int64]models.Stay, error) {
	staysByID := map[int64]models.Stay{stay.ID: stay}
	if stay.StayGroupID != nil {
		groupStays, err := model.Query[models.Stay]().WhereEq("property_id", propertyID).WhereEq("stay_group_id", *stay.StayGroupID).Get(ctx)
		if err != nil {
			return nil, nil, err
		}
		for _, gs := range groupStays {
			staysByID[gs.ID] = gs
		}
	}
	ids := []int64{primary.ID}
	for _, row := range rows {
		if row.FolioID != nil {
			ids = append(ids, *row.FolioID)
		}
		if row.Type == ManualRowRefund && row.PaymentID != nil {
			if payFolioID, err := db.SelectOne[int64](ctx, "select folio_id from payments where property_id = ? and id = ?", propertyID, *row.PaymentID); err == nil {
				ids = append(ids, payFolioID)
			}
		}
	}
	slices.Sort(ids)
	ids = slices.Compact(ids)
	locked, err := db.Select[models.Folio](ctx, "select * from folios where property_id = ? and id = any(?) order by id for update", propertyID, ids)
	if err != nil {
		return nil, nil, err
	}
	if len(locked) != len(ids) {
		return nil, nil, sql.ErrNoRows
	}
	out := make(map[int64]models.Folio, len(locked))
	for _, f := range locked {
		if !folioBelongsToStayScope(f, stay, staysByID) {
			return nil, nil, sql.ErrNoRows
		}
		out[f.ID] = f
	}
	return out, staysByID, nil
}

func folioBelongsToStayScope(f models.Folio, stay models.Stay, staysByID map[int64]models.Stay) bool {
	if f.StayID != nil {
		_, ok := staysByID[*f.StayID]
		return ok
	}
	if stay.StayGroupID != nil {
		if f.MasterStayGroupID != nil && *f.MasterStayGroupID == *stay.StayGroupID {
			return true
		}
		if f.ThirdPartyStayGroupID != nil && *f.ThirdPartyStayGroupID == *stay.StayGroupID {
			return true
		}
	}
	return false
}

func findReplayedManualBatchTx(ctx context.Context, propertyID int64, folios map[int64]models.Folio, key string) (ManualBatchResult, bool, error) {
	existing, err := model.Query[models.FolioManualBatch]().WhereEq("idempotency_key", key).First(ctx)
	if db.IsNotFound(err) {
		return ManualBatchResult{}, false, nil
	}
	if err != nil {
		return ManualBatchResult{}, false, err
	}
	if existing.PropertyID != propertyID {
		return ManualBatchResult{}, false, ErrManualBatchKeyMismatch
	}
	if _, ok := folios[existing.FolioID]; !ok {
		return ManualBatchResult{}, false, ErrManualBatchKeyMismatch
	}
	return ManualBatchResult{Batch: existing, Replayed: true}, true, nil
}

func propertyServiceDateFloorTx(ctx context.Context, prop *models.Property) (*date.Date, error) {
	first, err := db.SelectOne[date.Date](ctx, "select min(date) from business_dates where property_id = ? having count(*) > 0", prop.ID)
	if db.IsNotFound(err) || first.IsZero() {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &first, nil
}
