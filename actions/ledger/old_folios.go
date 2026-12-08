package ledger

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

const maxOldFolioRows = 500

type OldFolioRowKind string

const (
	OldRowRoom    OldFolioRowKind = "room"
	OldRowCharge  OldFolioRowKind = "charge"
	OldRowTax     OldFolioRowKind = "tax"
	OldRowPayment OldFolioRowKind = "payment"
)

func (k OldFolioRowKind) Valid() bool {
	return k == OldRowRoom || k == OldRowCharge || k == OldRowTax || k == OldRowPayment
}

type OldFolioRow struct {
	Key          string          `json:"key"`
	Kind         OldFolioRowKind `json:"kind"`
	ServiceDate  string          `json:"service_date"`
	ChargeItemID *int64          `json:"charge_item_id"`
	TaxID        *int64          `json:"tax_id"`
	Description  string          `json:"description"`
	Quantity     int             `json:"quantity"`
	Amount       string          `json:"amount"`
}

type SaveOldFolioInput struct {
	Rows         []OldFolioRow `json:"rows"`
	LegacyNumber *string       `json:"legacy_number"`
}

type SaveOldFolioResult struct {
	Replayed                bool
	AddedCount              int
	ChangedCount            int
	RemovedCount            int
	OpeningBalancesReversed int
}

type OldFolioPageData struct {
	StayID         int64               `json:"stay_id"`
	Reference      string              `json:"reference"`
	GoLiveDate     string              `json:"go_live_date"`
	LegacyNumber   string              `json:"legacy_number"`
	OpeningBalance string              `json:"opening_balance"`
	Rows           []OldFolioRow       `json:"rows"`
	ChargeItems    []models.ChargeItem `json:"charge_items"`
	Taxes          []models.Tax        `json:"taxes"`
}

var (
	ErrTooManyOldFolioRows         = errors.New("Copy at most 500 old folio lines at a time.")
	ErrNothingToSave               = errors.New("Add at least one old folio line before saving.")
	ErrDateNotBeforeGoLive         = errors.New("Each old folio line must have a service date before the property's go-live date.")
	ErrOldFolioRowInvalid          = errors.New("Check each old folio line's key, type, quantity and amount.")
	ErrOldFolioDuplicateKey        = errors.New("Each old folio line must have a unique key.")
	ErrOldFolioItemNotFound        = errors.New("Choose an active charge item or tax from this property.")
	ErrOldPaymentReferenceRequired = errors.New("Enter the old receipt or payment reference for each old-system payment.")
)

type preparedOldRow struct {
	row         OldFolioRow
	serviceDate date.Date
	unitAmount  numeric.Decimal
	description string
}

type liveOldEntry struct {
	key     string
	line    models.FolioLine
	payment *models.Payment
	row     OldFolioRow
}

// SaveOldFolio diffs and writes line-by-line migrated folio lines (room, charge, tax, old-system payment) in one transaction.
func SaveOldFolio(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, input SaveOldFolioInput) (SaveOldFolioResult, error) {
	if len(input.Rows) > maxOldFolioRows {
		return SaveOldFolioResult{}, ErrTooManyOldFolioRows
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (SaveOldFolioResult, error) {
		return saveOldFolioTx(ctx, prop, actor, stayID, input)
	})
}

func saveOldFolioTx(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, input SaveOldFolioInput) (SaveOldFolioResult, error) {
	goLive, inWindow, err := migrationWindow(ctx, prop)
	if err != nil {
		return SaveOldFolioResult{}, err
	}
	if !inWindow {
		return SaveOldFolioResult{}, ErrMigrationWindowClosed
	}
	if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
		return SaveOldFolioResult{}, err
	}
	stay, err := LockStay(ctx, prop.ID, stayID)
	if err != nil {
		return SaveOldFolioResult{}, err
	}
	folio, err := FindOrCreateFolio(ctx, prop, &stay)
	if err != nil {
		return SaveOldFolioResult{}, err
	}
	if folio.Status != models.FolioOpen {
		return SaveOldFolioResult{}, ErrFolioNotOpen
	}
	live, versions, err := loadLiveOldFolioEntries(ctx, prop.ID, folio.ID)
	if err != nil {
		return SaveOldFolioResult{}, err
	}
	numberChanged, newLegacy := legacyNumberChange(folio.LegacyNumber, input.LegacyNumber)
	if len(input.Rows) == 0 && len(live) == 0 && !numberChanged {
		return SaveOldFolioResult{}, ErrNothingToSave
	}
	prepared, err := prepareOldFolioRows(ctx, prop.ID, stay, goLive, input.Rows)
	if err != nil {
		return SaveOldFolioResult{}, err
	}
	return applyOldFolioDiffTx(ctx, prop, actor, stay, folio, goLive, prepared, live, versions, numberChanged, newLegacy)
}

func legacyNumberChange(current, incoming *string) (bool, string) {
	if incoming == nil {
		return false, ""
	}
	trimmed := strings.TrimSpace(*incoming)
	cur := ""
	if current != nil {
		cur = *current
	}
	return cur != trimmed, trimmed
}

func prepareOldFolioRows(ctx context.Context, propertyID int64, stay models.Stay, goLive date.Date, rows []OldFolioRow) ([]preparedOldRow, error) {
	unitType, err := model.Query[models.UnitType]().WhereEq("property_id", propertyID).WhereEq("id", stay.UnitTypeID).First(ctx)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]bool, len(rows))
	out := make([]preparedOldRow, 0, len(rows))
	for _, raw := range rows {
		raw.Key = strings.ToLower(strings.TrimSpace(raw.Key))
		if raw.Key == "" || strings.Contains(raw.Key, "~") || !raw.Kind.Valid() {
			return nil, ErrOldFolioRowInvalid
		}
		if seen[raw.Key] {
			return nil, ErrOldFolioDuplicateKey
		}
		seen[raw.Key] = true
		item, err := validateOldFolioRow(ctx, propertyID, unitType.Name, goLive, raw)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, nil
}

func validateOldFolioRow(ctx context.Context, propertyID int64, unitTypeName string, goLive date.Date, row OldFolioRow) (preparedOldRow, error) {
	serviceDate, err := date.Parse(row.ServiceDate)
	if err != nil {
		return preparedOldRow{}, ErrOldFolioRowInvalid
	}
	if !serviceDate.Before(goLive) {
		return preparedOldRow{}, ErrDateNotBeforeGoLive
	}
	amount, err := numeric.Parse(strings.TrimSpace(row.Amount))
	if err != nil || amount.Sign() <= 0 || !amount.Equal(amount.Round(2)) {
		return preparedOldRow{}, ErrAmountInvalid
	}
	if row.Quantity < 1 || row.Quantity > 999 || ((row.Kind == OldRowTax || row.Kind == OldRowPayment) && row.Quantity != 1) {
		return preparedOldRow{}, ErrOldFolioRowInvalid
	}
	desc, err := resolveOldRowDescription(ctx, propertyID, unitTypeName, row)
	if err != nil {
		return preparedOldRow{}, err
	}
	row.Amount = amount.Round(2).String()
	row.Description = desc
	return preparedOldRow{row: row, serviceDate: serviceDate, unitAmount: amount.Round(2), description: desc}, nil
}

func resolveOldRowDescription(ctx context.Context, propertyID int64, unitTypeName string, row OldFolioRow) (string, error) {
	written := strings.TrimSpace(row.Description)
	switch row.Kind {
	case OldRowRoom:
		if written != "" {
			return written, nil
		}
		return "Room · " + unitTypeName, nil
	case OldRowCharge:
		if row.ChargeItemID == nil {
			return "", ErrOldFolioItemNotFound
		}
		item, err := model.Query[models.ChargeItem]().WhereEq("property_id", propertyID).WhereEq("id", *row.ChargeItemID).WhereEq("active", true).First(ctx)
		if db.IsNotFound(err) {
			return "", ErrOldFolioItemNotFound
		}
		if err != nil {
			return "", err
		}
		if written != "" {
			return written, nil
		}
		return item.Name, nil
	case OldRowTax:
		if row.TaxID == nil {
			return "", ErrOldFolioItemNotFound
		}
		tax, err := model.Query[models.Tax]().WhereEq("property_id", propertyID).WhereEq("id", *row.TaxID).First(ctx)
		if db.IsNotFound(err) {
			return "", ErrOldFolioItemNotFound
		}
		if err != nil {
			return "", err
		}
		if written != "" {
			return written, nil
		}
		return tax.Name, nil
	case OldRowPayment:
		if written == "" {
			return "", ErrOldPaymentReferenceRequired
		}
		return written, nil
	default:
		return "", ErrOldFolioRowInvalid
	}
}

func parseMigratedLineKey(folioID int64, key string) (string, int, bool) {
	prefix := fmt.Sprintf("migrated:%d:", folioID)
	if !strings.HasPrefix(key, prefix) {
		return "", 0, false
	}
	rest := strings.TrimPrefix(key, prefix)
	base, verStr, hasVer := strings.Cut(rest, "~")
	if !hasVer {
		return base, 1, base != ""
	}
	ver, err := strconv.Atoi(verStr)
	if err != nil || base == "" {
		return "", 0, false
	}
	return base, ver + 1, true
}

func oldFolioLineKey(folioID int64, key string, version int) string {
	if version <= 0 {
		return fmt.Sprintf("migrated:%d:%s", folioID, key)
	}
	return fmt.Sprintf("migrated:%d:%s~%d", folioID, key, version)
}

func oldFolioRowsMatch(a preparedOldRow, b liveOldEntry) bool {
	if a.row.Kind != b.row.Kind || a.row.ServiceDate != b.row.ServiceDate || a.row.Quantity != b.row.Quantity {
		return false
	}
	if a.row.Amount != b.row.Amount || a.description != b.row.Description {
		return false
	}
	return ptrEqualInt64(a.row.ChargeItemID, b.row.ChargeItemID) && ptrEqualInt64(a.row.TaxID, b.row.TaxID)
}

func ptrEqualInt64(a, b *int64) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

func oldRowFromLine(line models.FolioLine, payment *models.Payment, key string) OldFolioRow {
	row := OldFolioRow{
		Key:          key,
		ServiceDate:  line.ServiceDate.String(),
		ChargeItemID: line.ChargeItemID,
		TaxID:        line.TaxID,
		Description:  line.Description,
		Quantity:     line.Quantity,
		Amount:       line.UnitAmount.Round(2).String(),
	}
	switch {
	case payment != nil:
		row.Kind = OldRowPayment
		row.Quantity = 1
		row.Amount = payment.Amount.Round(2).String()
		if payment.Reference != nil {
			row.Description = *payment.Reference
		}
	case line.Kind == models.TransactionTax:
		row.Kind = OldRowTax
	case line.ChargeItemID != nil:
		row.Kind = OldRowCharge
	default:
		row.Kind = OldRowRoom
	}
	return row
}
