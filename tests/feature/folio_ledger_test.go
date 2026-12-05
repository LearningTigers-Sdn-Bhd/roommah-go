package feature_test

import (
	"context"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/ledger"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func assertBalance(t *testing.T, ctx context.Context, folioID int64, want string) {
	t.Helper()
	got, err := ledger.FolioBalance(ctx, folioID)
	if err != nil {
		t.Fatal(err)
	}
	if got.String() != want {
		t.Fatalf("folio balance = %s, want %s", got, want)
	}
}

func TestFolioBalanceIsSumOfSignedLinesAndReversalCancels(t *testing.T) {
	client := tests.New(t)
	folio := client.Create(factories.Folio)
	ctx := client.Context()

	assertBalance(t, ctx, folio.ID, "0.00")

	charge := client.Create(factories.FolioLine.For("folio", folio), func(l *models.FolioLine) {
		l.UnitAmount = numeric.MustParse("250.00")
		l.Amount = numeric.MustParse("250.00")
	})
	client.Create(factories.FolioLine.For("folio", folio), func(l *models.FolioLine) {
		l.Kind = models.TransactionPayment
		l.Description = "Cash"
		l.UnitAmount = numeric.MustParse("100.00")
		l.Amount = numeric.MustParse("-100.00")
		l.IdempotencyKey = "payment:test-1"
	})
	assertBalance(t, ctx, folio.ID, "150.00")

	client.Create(factories.FolioLine.For("folio", folio), func(l *models.FolioLine) {
		l.Kind = charge.Kind
		l.Description = "Reversal: " + charge.Description
		l.UnitAmount = charge.UnitAmount
		l.Amount = charge.Amount.Neg()
		l.ReversalOfID = new(charge.ID)
		l.IdempotencyKey = "reverse:test-charge"
	})
	assertBalance(t, ctx, folio.ID, "-100.00")
}

func TestDuplicateIdempotencyKeyIsRejected(t *testing.T) {
	client := tests.New(t)
	folio := client.Create(factories.Folio)

	client.Create(factories.FolioLine.For("folio", folio), func(l *models.FolioLine) {
		l.IdempotencyKey = "night:1"
	})

	err := db.Transaction(client.Context(), func(ctx context.Context) error {
		_, err := factories.FolioLine.For("folio", folio).Create(ctx, func(l *models.FolioLine) {
			l.IdempotencyKey = "night:1"
		})
		return err
	})
	if !db.IsUniqueViolation(err) {
		t.Fatalf("expected unique violation for duplicate idempotency_key, got %v", err)
	}

	client.AssertDatabaseCount("folio_lines", 1)
}

func TestDatabaseRefusesUpdateAndDeleteOnFolioLines(t *testing.T) {
	client := tests.New(t)
	line := client.Create(factories.FolioLine)

	err := db.Transaction(client.Context(), func(ctx context.Context) error {
		_, err := db.Exec(ctx, "update folio_lines set amount = ? where id = ?", "1.00", line.ID)
		return err
	})
	if err == nil || !strings.Contains(err.Error(), "immutable ledger") {
		t.Fatalf("expected immutable ledger error on update, got %v", err)
	}

	err = db.Transaction(client.Context(), func(ctx context.Context) error {
		_, err := db.Exec(ctx, "delete from folio_lines where id = ?", line.ID)
		return err
	})
	if err == nil || !strings.Contains(err.Error(), "immutable ledger") {
		t.Fatalf("expected immutable ledger error on delete, got %v", err)
	}

	fresh, err := model.Find[models.FolioLine](client.Context(), line.ID)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.Amount.String() != "100.00" {
		t.Fatalf("line amount changed to %s, want 100.00", fresh.Amount)
	}
}

func TestFolioStatusTransitions(t *testing.T) {
	if !models.FolioOpen.CanTransitionTo(models.FolioClosed) {
		t.Error("expected open -> closed allowed")
	}
	if !models.FolioClosed.CanTransitionTo(models.FolioOpen) {
		t.Error("expected closed -> open allowed")
	}
	if !models.FolioOpen.CanTransitionTo(models.FolioVoided) {
		t.Error("expected open -> voided allowed")
	}
	if models.FolioClosed.CanTransitionTo(models.FolioVoided) {
		t.Error("expected closed -> voided disallowed")
	}
	if models.FolioVoided.CanTransitionTo(models.FolioOpen) {
		t.Error("expected voided -> open disallowed")
	}
}

func TestSpikeSeederCreatesPropertyUnitsRatePlanAndTax(t *testing.T) {
	client := tests.New(t)
	client.Seed("spike")

	client.AssertDatabaseHas("properties", db.Values{"code": "RM1101", "currency": "MYR"})
	client.AssertDatabaseHas("users", db.Values{"email": "host@roommah.test"})
	client.AssertDatabaseCount("unit_types", 1)
	client.AssertDatabaseCount("units", 2)
	client.AssertDatabaseCount("rate_plans", 1)
	client.AssertDatabaseHas("taxes", db.Values{"code": "SST8"})
}
