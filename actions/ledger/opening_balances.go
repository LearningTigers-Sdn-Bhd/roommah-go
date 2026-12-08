package ledger

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

// migrationWindowDays is how long after go-live staff may still carry balances over from the old system (Estatell's default).
const migrationWindowDays = 60

const openingBalanceSource = "opening_balance"

var (
	ErrMigrationWindowClosed = errors.New("Opening balances can only be set in the first 60 days after go-live. Post a charge or adjustment instead.")
	ErrOpeningAmount         = errors.New("Enter the old folio's balance with at most 2 decimal places.")
)

// SetOpeningBalance carries one amount over from the old system's folio. Changing it reverses the earlier line and posts
// the new amount; zero leaves no line. A negative amount is a credit the guest already paid.
func SetOpeningBalance(ctx context.Context, prop *models.Property, actor *models.User, stayID int64, amount numeric.Decimal, legacyNumber string) error {
	legacyNumber = strings.TrimSpace(legacyNumber)
	if !amount.Equal(amount.Round(2)) {
		return ErrOpeningAmount
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		serviceDate, inWindow, err := migrationWindow(ctx, prop)
		if err != nil {
			return err
		}
		if !inWindow {
			return ErrMigrationWindowClosed
		}
		if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
			return err
		}
		stay, err := model.Query[models.Stay]().WhereEq("property_id", prop.ID).WhereEq("id", stayID).First(ctx)
		if err != nil {
			return err
		}
		folio, err := FindOrCreateFolio(ctx, prop, &stay)
		if err != nil {
			return err
		}
		if folio.Status != models.FolioOpen {
			return ErrFolioNotOpen
		}
		return replaceOpeningLine(ctx, prop, actor, folio, amount, legacyNumber, serviceDate)
	})
}

// migrationWindow returns the go-live date, the property's first business date, and whether staff may still set
// opening balances or copy old folios.
func migrationWindow(ctx context.Context, prop *models.Property) (date.Date, bool, error) {
	days := migrationWindowDays
	settingDays, err := db.SelectOne[int](ctx, "select migration_window_days from property_settings where property_id = ?", prop.ID)
	if err == nil {
		days = settingDays
	} else if !db.IsNotFound(err) {
		return date.Date{}, false, err
	}
	goLive, err := db.SelectOne[date.Date](ctx, "select min(date) from business_dates where property_id = ? having count(*) > 0", prop.ID)
	if db.IsNotFound(err) {
		return prop.BusinessDate, days > 0, nil
	}
	if err != nil {
		return date.Date{}, false, err
	}
	return goLive, days > 0 && !prop.BusinessDate.After(goLive.AddDays(days)), nil
}

// OpeningBalance is the amount carried over from the old system and the old folio's number, for the folio page.
type OpeningBalance struct {
	Amount       string `json:"amount"`
	LegacyNumber string `json:"legacyNumber"`
}

// OpeningBalanceFor returns the stay's live opening balance, and false once the migration window has closed.
func OpeningBalanceFor(ctx context.Context, prop *models.Property, stayID int64) (OpeningBalance, bool, error) {
	_, inWindow, err := migrationWindow(ctx, prop)
	if err != nil || !inWindow {
		return OpeningBalance{}, false, err
	}
	row, err := db.SelectOne[OpeningBalance](ctx, `select coalesce((select sum(l.amount) from folio_lines l where l.folio_id = f.id and l.source_type = ?
		and l.reversal_of_id is null and not exists (select 1 from folio_lines r where r.reversal_of_id = l.id)), 0)::text as amount,
		coalesce(f.legacy_number, '') as legacy_number from folios f where f.property_id = ? and f.stay_id = ? and f.status <> 'voided'`,
		openingBalanceSource, prop.ID, stayID)
	if db.IsNotFound(err) {
		return OpeningBalance{Amount: "0"}, true, nil
	}
	return row, err == nil, err
}

func replaceOpeningLine(ctx context.Context, prop *models.Property, actor *models.User, folio models.Folio, amount numeric.Decimal, legacyNumber string, serviceDate date.Date) error {
	live, err := db.Select[models.FolioLine](ctx, `select * from folio_lines l where l.folio_id = ? and l.source_type = ? and l.reversal_of_id is null
		and not exists (select 1 from folio_lines r where r.reversal_of_id = l.id)`, folio.ID, openingBalanceSource)
	if err != nil {
		return err
	}
	current := numeric.New(0, 2)
	for _, line := range live {
		current = current.Add(line.Amount)
	}
	if current.Equal(amount) && (folio.LegacyNumber == nil && legacyNumber == "" || folio.LegacyNumber != nil && *folio.LegacyNumber == legacyNumber) {
		return nil
	}
	for _, line := range live {
		if _, err := writeLineReversals(ctx, prop, actor, folio.ID, line); err != nil {
			return err
		}
	}
	if _, err := db.Exec(ctx, "update folios set legacy_number = nullif(?, ''), updated_at = now() where id = ?", legacyNumber, folio.ID); err != nil {
		return err
	}
	if !amount.IsZero() {
		if _, err := reverseAllMigratedLinesTx(ctx, prop, actor, folio.ID); err != nil {
			return err
		}
		if err := postOpeningLine(ctx, prop, actor, folio.ID, amount, legacyNumber, serviceDate); err != nil {
			return err
		}
	}
	return core.LogActivity(ctx, &prop.ID, actor, "folio.opening_balance_changed", "folio", folio.ID,
		map[string]any{"from": current.String(), "to": amount.String(), "legacy_number": legacyNumber})
}

func postOpeningLine(ctx context.Context, prop *models.Property, actor *models.User, folioID int64, amount numeric.Decimal, legacyNumber string, serviceDate date.Date) error {
	posted, err := db.SelectOne[int](ctx, "select count(*) from folio_lines where folio_id = ? and source_type = ? and reversal_of_id is null", folioID, openingBalanceSource)
	if err != nil {
		return err
	}
	kind, description := models.TransactionCharge, "Opening balance"
	if amount.Sign() < 0 {
		kind, description = models.TransactionAdjustment, "Opening credit"
	}
	if legacyNumber != "" {
		description += " · old folio " + legacyNumber
	}
	line := models.FolioLine{FolioID: folioID, Kind: kind, Description: description, Quantity: 1, UnitAmount: amount, Amount: amount,
		PostingDate: prop.BusinessDate, ServiceDate: serviceDate, SourceType: new(openingBalanceSource), SourceID: new(folioID),
		IdempotencyKey: fmt.Sprintf("opening:%d:%d", folioID, posted+1), UserID: actorID(actor)}
	return model.Create(ctx, &line)
}
