package ledger

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var ErrPaymentKeyConflict = errors.New("This payment key was used on another folio.")

func RecordGroupPayment(ctx context.Context, prop *models.Property, actor *models.User, groupID, folioID int64, input RecordPaymentInput) (PaymentResult, error) {
	if err := validatePaymentInput(prop, input); err != nil {
		return PaymentResult{}, err
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (PaymentResult, error) {
		if err := EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate); err != nil {
			return PaymentResult{}, err
		}
		folio, err := lockGroupFolio(ctx, prop.ID, groupID, folioID)
		if err != nil {
			return PaymentResult{}, err
		}
		key := "payment:" + strings.TrimSpace(input.IdempotencyKey)
		if replay, exists, err := recordedFolioPayment(ctx, prop.ID, folio, key); err != nil || exists {
			return replay, err
		}
		if folio.Status != models.FolioOpen {
			return PaymentResult{}, ErrFolioNotOpen
		}
		return writeGroupPayment(ctx, prop, actor, groupID, folio, input, key)
	})
}

func writeGroupPayment(ctx context.Context, prop *models.Property, actor *models.User, groupID int64, folio models.Folio, input RecordPaymentInput, key string) (PaymentResult, error) {
	stayID, err := db.SelectOne[int64](ctx, "select id from stays where property_id = ? and stay_group_id = ? order by id limit 1", prop.ID, groupID)
	if err != nil {
		return PaymentResult{}, err
	}
	if folio.StayID != nil {
		stayID = *folio.StayID
	}
	cfg, method, label, err := resolvePaymentMethod(ctx, prop.ID, input)
	if err != nil {
		return PaymentResult{}, err
	}
	pricingMethod := cfg
	if input.verifiedProof {
		pricingMethod = nil
	}
	quote, err := QuotePayment(ctx, prop, pricingMethod, input.Amount)
	if err != nil {
		return PaymentResult{}, err
	}
	received := prop.BusinessDate
	if input.ReceivedOn != nil {
		received = *input.ReceivedOn
	}
	return WritePaymentLedger(ctx, prop, actor, folio, stayID, cfg, method, label, quote, input, received, key)
}

func recordedFolioPayment(ctx context.Context, propertyID int64, folio models.Folio, key string) (PaymentResult, bool, error) {
	line, err := db.SelectOne[models.FolioLine](ctx, `
		select l.* from folio_lines l join folios f on f.id = l.folio_id where f.property_id = ? and l.idempotency_key = ?
	`, propertyID, key)
	if db.IsNotFound(err) {
		return PaymentResult{}, false, nil
	}
	if err != nil {
		return PaymentResult{}, false, err
	}
	if line.FolioID != folio.ID {
		return PaymentResult{}, false, ErrPaymentKeyConflict
	}
	payment, err := model.Query[models.Payment]().WhereEq("property_id", propertyID).WhereEq("folio_line_id", line.ID).First(ctx)
	return PaymentResult{Payment: payment, Folio: folio, Line: line, Replayed: true}, true, err
}
