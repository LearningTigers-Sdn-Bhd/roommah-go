package actions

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

var (
	ErrPayoutIdempotencyRequired = errors.New("an idempotency key is required for every owner payout")
	ErrPayoutIdempotencyConflict = errors.New("this idempotency key was already used for a different statement")
	ErrPayoutStatementNotIssued  = errors.New("payouts can only be recorded against an issued statement")
	ErrPayoutNothingOwed         = errors.New("no positive payout amount is owed on this statement")
	ErrPayoutAmountInvalid       = errors.New("payout amount must be greater than 0.00 with at most 2 decimals")
	ErrPayoutExceedsOwed         = errors.New("payout amount exceeds the remaining amount owed on this statement")
	ErrPayoutPaidOnInFuture      = errors.New("payout date cannot be after the property business date")
	ErrPayoutMethodInvalid       = errors.New("invalid payout method")
)

type OwnerPayoutInput struct {
	Amount         numeric.Decimal
	PaidOn         date.Date
	Method         models.OwnerPayoutMethod
	Reference      *string
	Notes          *string
	IdempotencyKey string
}

type RecordPayoutResult struct {
	Payout   models.OwnerPayout
	Replayed bool
}

type OwnerPayoutView struct {
	ID              int64                           `json:"id"`
	StatementID     int64                           `json:"statementId"`
	StatementNumber string                          `json:"statementNumber"`
	Number          string                          `json:"number"`
	Month           string                          `json:"month"`
	MonthLabel      string                          `json:"monthLabel"`
	Amount          string                          `json:"amount"`
	PaidOn          string                          `json:"paidOn"`
	Method          string                          `json:"method"`
	MethodLabel     string                          `json:"methodLabel"`
	Reference       *string                         `json:"reference"`
	Notes           *string                         `json:"notes"`
	BankSnapshot    *models.OwnerPayoutBankSnapshot `json:"bankSnapshot"`
	CreatedAt       string                          `json:"createdAt"`
}

func RecordOwnerPayout(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	statementID int64,
	input OwnerPayoutInput,
) (RecordPayoutResult, error) {
	idemKey := strings.TrimSpace(input.IdempotencyKey)
	if idemKey == "" || len(idemKey) > 120 {
		return RecordPayoutResult{}, ErrPayoutIdempotencyRequired
	}
	if !models.IsValidOwnerPayoutMethod(input.Method) {
		return RecordPayoutResult{}, ErrPayoutMethodInvalid
	}
	if input.Amount.Sign() <= 0 || !input.Amount.Equal(input.Amount.Round(2)) {
		return RecordPayoutResult{}, ErrPayoutAmountInvalid
	}
	if input.PaidOn.After(prop.BusinessDate) {
		return RecordPayoutResult{}, ErrPayoutPaidOnInFuture
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (RecordPayoutResult, error) {
		st, err := lockStatementForPayoutTx(ctx, prop.ID, statementID)
		if err != nil {
			return RecordPayoutResult{}, err
		}

		// Checked under the owner lock, so a double submit replays instead of hitting the unique index.
		if existing, err := model.Query[models.OwnerPayout]().WhereEq("idempotency_key", idemKey).First(ctx); err == nil {
			if existing.PropertyID == prop.ID && existing.OwnerStatementID == statementID {
				return RecordPayoutResult{Payout: existing, Replayed: true}, nil
			}
			return RecordPayoutResult{}, ErrPayoutIdempotencyConflict
		} else if !db.IsNotFound(err) {
			return RecordPayoutResult{}, err
		}

		if st.Status != models.OwnerStatementIssued {
			return RecordPayoutResult{}, ErrPayoutStatementNotIssued
		}
		if st.OwnerAmount.Sign() <= 0 {
			return RecordPayoutResult{}, ErrPayoutNothingOwed
		}

		paidCents, err := loadOwnerMonthPaidCents(ctx, prop.ID, st.UnitOwnerID, st.Month)
		if err != nil {
			return RecordPayoutResult{}, err
		}
		remainingCents := core.DecimalToCents(st.OwnerAmount) - paidCents
		if remainingCents <= 0 || core.DecimalToCents(input.Amount) > remainingCents {
			return RecordPayoutResult{}, ErrPayoutExceedsOwed
		}

		payout, err := insertOwnerPayoutTx(ctx, prop, actor, st, input, idemKey)
		if err != nil {
			return RecordPayoutResult{}, err
		}

		err = core.LogActivity(ctx, new(prop.ID), actor, "owner_payout.recorded", "owner_payout", payout.ID, map[string]any{
			"number": payout.Number, "statement_id": st.ID, "statement_number": st.Number,
			"unit_owner_id": st.UnitOwnerID, "month": st.Month.Format("2006-01"),
			"amount": payout.Amount.String(), "method": payout.Method, "paid_on": payout.PaidOn.String(),
			"idempotency_key": payout.IdempotencyKey,
		})
		return RecordPayoutResult{Payout: payout, Replayed: false}, err
	})
}

// lockStatementForPayoutTx locks the owner before the statement, the same order
// IssueOwnerStatement uses, so a payout racing a reissue waits instead of deadlocking.
func lockStatementForPayoutTx(ctx context.Context, propertyID, statementID int64) (models.OwnerStatement, error) {
	ownerID, err := db.SelectOne[int64](ctx, "select unit_owner_id from owner_statements where id = ? and property_id = ?", statementID, propertyID)
	if err != nil {
		return models.OwnerStatement{}, err
	}
	if _, err := db.SelectOne[models.UnitOwner](ctx, "select * from unit_owners where id = ? and property_id = ? for update", ownerID, propertyID); err != nil {
		return models.OwnerStatement{}, err
	}
	return db.SelectOne[models.OwnerStatement](ctx, "select * from owner_statements where id = ? and property_id = ? for update", statementID, propertyID)
}

func insertOwnerPayoutTx(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	st models.OwnerStatement,
	input OwnerPayoutInput,
	idemKey string,
) (models.OwnerPayout, error) {
	seq, err := core.NextPropertySequence(ctx, "owner_payouts", prop.ID)
	if err != nil {
		return models.OwnerPayout{}, err
	}
	var actorID *int64
	if actor != nil {
		actorID = new(actor.ID)
	}

	var bankSnap *models.OwnerPayoutBankSnapshot
	if bank, err := model.Query[models.UnitOwnerBankAccount]().WhereEq("property_id", prop.ID).WhereEq("unit_owner_id", st.UnitOwnerID).First(ctx); err == nil {
		bankSnap = &models.OwnerPayoutBankSnapshot{
			BankName:            bank.BankName,
			AccountName:         bank.AccountName,
			AccountNumberMasked: bank.MaskedAccountNumber(),
			SwiftCode:           bank.SwiftCode,
		}
	}

	payout := models.OwnerPayout{
		PropertyID: prop.ID, UnitOwnerID: st.UnitOwnerID, OwnerStatementID: st.ID,
		Month: st.Month, Number: fmt.Sprintf("OP-%s-%05d", prop.Code, seq),
		Amount: input.Amount.Round(2), PaidOn: input.PaidOn, Method: input.Method,
		Reference: core.TrimOptional(input.Reference), Notes: core.TrimOptional(input.Notes),
		BankSnapshot: db.NewJSON(bankSnap), IdempotencyKey: idemKey, RecordedBy: actorID,
	}
	if err := model.Create(ctx, &payout); err != nil {
		return models.OwnerPayout{}, err
	}
	return payout, nil
}

func loadOwnerMonthPaidCents(ctx context.Context, propertyID, ownerID int64, firstDay date.Date) (int64, error) {
	total, err := db.SelectOne[numeric.Decimal](ctx, `
		select coalesce(sum(amount), 0)
		from owner_payouts
		where property_id = ? and unit_owner_id = ? and month = ?
	`, propertyID, ownerID, firstDay)
	if err != nil {
		return 0, err
	}
	return core.DecimalToCents(total), nil
}

func loadOwnerPayoutViews(ctx context.Context, propertyID, ownerID int64, monthFilter *date.Date) ([]OwnerPayoutView, error) {
	type joinedPayout struct {
		models.OwnerPayout
		StatementNumber string `db:"statement_number"`
	}
	var rows []joinedPayout
	var err error
	if monthFilter != nil {
		rows, err = db.Select[joinedPayout](ctx, `
			select op.*, os.number as statement_number
			from owner_payouts op
			join owner_statements os on os.id = op.owner_statement_id
			where op.property_id = ? and op.unit_owner_id = ? and op.month = ?
			order by op.paid_on desc, op.id desc
		`, propertyID, ownerID, *monthFilter)
	} else {
		rows, err = db.Select[joinedPayout](ctx, `
			select op.*, os.number as statement_number
			from owner_payouts op
			join owner_statements os on os.id = op.owner_statement_id
			where op.property_id = ? and op.unit_owner_id = ?
			order by op.paid_on desc, op.id desc
		`, propertyID, ownerID)
	}
	if err != nil {
		return nil, err
	}
	out := make([]OwnerPayoutView, 0, len(rows))
	for _, r := range rows {
		out = append(out, toPayoutView(r.OwnerPayout, r.StatementNumber))
	}
	return out, nil
}

func toPayoutView(p models.OwnerPayout, stmtNum string) OwnerPayoutView {
	return OwnerPayoutView{
		ID: p.ID, StatementID: p.OwnerStatementID, StatementNumber: stmtNum,
		Number: p.Number, Month: p.Month.Format("2006-01"), MonthLabel: p.Month.Format("January 2006"),
		Amount: p.Amount.Round(2).String(), PaidOn: p.PaidOn.String(),
		Method: string(p.Method), MethodLabel: p.Method.Label(),
		Reference: p.Reference, Notes: p.Notes, BankSnapshot: p.BankSnapshot.V,
		CreatedAt: p.CreatedAt.Format("2006-01-02 15:04"),
	}
}
