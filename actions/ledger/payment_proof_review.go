package ledger

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

var (
	ErrProofReviewed     = errors.New("This payment proof has already been reviewed.")
	ErrProofRejectReason = errors.New("Enter a rejection reason up to 500 characters.")
)

type PaymentProofScope struct {
	PropertyID int64
	GroupID    int64
	CompanyID  int64
}

func (s PaymentProofScope) filter() (string, int64) {
	if s.CompanyID != 0 {
		return "company_id", s.CompanyID
	}
	return "stay_group_id", s.GroupID
}

func PaymentProofs(ctx context.Context, scope PaymentProofScope) ([]models.PaymentProof, error) {
	column, id := scope.filter()
	rows, err := model.Query[models.PaymentProof]().WhereEq("property_id", scope.PropertyID).
		WhereEq(column, id).OrderByDesc("id").Get(ctx)
	for i := range rows {
		rows[i].StatusLabel = rows[i].Status.Label()
	}
	return rows, err
}

func FindPaymentProof(ctx context.Context, scope PaymentProofScope, proofID int64) (models.PaymentProof, error) {
	column, id := scope.filter()
	return model.Query[models.PaymentProof]().WhereEq("property_id", scope.PropertyID).
		WhereEq(column, id).WhereEq("id", proofID).First(ctx)
}

func PaymentProofMethods(ctx context.Context, propertyID int64) ([]models.PaymentMethodConfig, error) {
	methods, err := ArPaymentMethods(ctx, propertyID)
	if err != nil {
		return nil, err
	}
	isBank := func(m models.PaymentMethodConfig) bool { return m.Type == models.MethodBankTransfer }
	if slices.ContainsFunc(methods, isBank) {
		methods = slices.DeleteFunc(methods, func(m models.PaymentMethodConfig) bool { return !isBank(m) })
	}
	return methods, nil
}

func AcceptPaymentProof(ctx context.Context, prop *models.Property, actor *models.User, scope PaymentProofScope, proofID, methodID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		proof, err := lockProofForReview(ctx, scope, proofID)
		if err != nil {
			return err
		}
		methods, err := PaymentProofMethods(ctx, prop.ID)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(methods, func(m models.PaymentMethodConfig) bool { return m.ID == methodID }) {
			return ErrMethodNotAvailable
		}
		event := "payment_slip.accepted"
		if proof.CompanyID != nil {
			err = postCompanySlip(ctx, prop, actor, &proof, methodID)
		} else {
			event = "payment_proof.accepted"
			err = postBookingProof(ctx, prop, actor, &proof, methodID)
		}
		if err != nil {
			return err
		}
		proof.Status = models.PaymentProofAccepted
		return finishProofReview(ctx, actor, &proof, event)
	})
}

func RejectPaymentProof(ctx context.Context, actor *models.User, scope PaymentProofScope, proofID int64, reason string) error {
	reason = strings.TrimSpace(reason)
	if reason == "" || utf8.RuneCountInString(reason) > 500 {
		return ErrProofRejectReason
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		proof, err := lockProofForReview(ctx, scope, proofID)
		if err != nil {
			return err
		}
		proof.Status, proof.RejectReason = models.PaymentProofRejected, &reason
		return finishProofReview(ctx, actor, &proof, "payment_proof.rejected")
	})
}

func lockProofForReview(ctx context.Context, scope PaymentProofScope, proofID int64) (models.PaymentProof, error) {
	column, id := scope.filter()
	proof, err := db.SelectOne[models.PaymentProof](ctx,
		"select * from payment_proofs where property_id = ? and "+column+" = ? and id = ? for update",
		scope.PropertyID, id, proofID)
	if err == nil && !proof.Status.CanTransitionTo(models.PaymentProofAccepted) {
		return proof, ErrProofReviewed
	}
	return proof, err
}

func finishProofReview(ctx context.Context, actor *models.User, proof *models.PaymentProof, event string) error {
	proof.ReviewedBy, proof.ReviewedAt = &actor.ID, new(date.Now(ctx))
	if err := model.Save(ctx, proof); err != nil {
		return err
	}
	return core.LogActivity(ctx, &proof.PropertyID, actor, event, "payment_proof", proof.ID, map[string]any{
		"payment_id": proof.PaymentID, "ar_payment_id": proof.ArPaymentID, "reason": proof.RejectReason,
	})
}

func postBookingProof(ctx context.Context, prop *models.Property, actor *models.User, proof *models.PaymentProof, methodID int64) error {
	group, err := LockStayGroup(ctx, prop.ID, *proof.StayGroupID)
	if err != nil {
		return err
	}
	if group.CompanyID == nil {
		return ErrProofBookingClosed
	}
	if _, err := PortalBookingProof(ctx, prop.ID, *group.CompanyID, group.ID, proof.ID); err != nil {
		if db.IsNotFound(err) {
			return ErrProofBookingClosed
		}
		return err
	}
	folioID, _, err := bookingProofTarget(ctx, models.Company{ID: *group.CompanyID, PropertyID: prop.ID}, group.ID)
	if err != nil {
		return err
	}
	if folioID == nil {
		id, err := db.SelectOne[int64](ctx, `select f.id from folios f
			join stays s on s.property_id = f.property_id and s.id = f.stay_id
			where f.property_id = ? and s.stay_group_id = ? and f.status = 'open'
			and s.status in ('confirmed', 'checked_in') order by s.id, f.id limit 1`, prop.ID, group.ID)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrProofBookingClosed
		}
		if err != nil {
			return err
		}
		folioID = &id
	}
	payment, err := RecordGroupPayment(ctx, prop, actor, group.ID, *folioID, RecordPaymentInput{
		PaymentMethodID: &methodID, Amount: proof.Amount, Purpose: models.PurposeAdvance, Reference: proof.Reference,
		IdempotencyKey: fmt.Sprintf("proof:%d", proof.ID), verifiedProof: true,
	})
	if err != nil {
		return err
	}
	if payment.Replayed {
		return ErrProofReviewed
	}
	proof.PaymentID = &payment.Payment.ID
	return nil
}

func postCompanySlip(ctx context.Context, prop *models.Property, actor *models.User, proof *models.PaymentProof, methodID int64) error {
	companyID := *proof.CompanyID
	res, err := RecordArPayment(ctx, prop, actor, companyID, ArPaymentInput{
		PaymentMethodID: methodID, Amount: proof.Amount.String(), Reference: core.DerefString(proof.Reference),
		IdempotencyKey: fmt.Sprintf("slip:%d", proof.ID), verifiedProof: true,
	})
	if err != nil {
		return err
	}
	if res.Replayed {
		return ErrProofReviewed
	}
	payment := res.Payment
	if err := allocateSlipInvoice(ctx, actor, proof, payment); err != nil {
		return err
	}
	if _, err := AutoAllocateArPayment(ctx, actor, prop.ID, companyID, payment.ID); err != nil {
		return err
	}
	proof.ArPaymentID = &payment.ID
	return nil
}

func allocateSlipInvoice(ctx context.Context, actor *models.User, proof *models.PaymentProof, payment models.ArPayment) error {
	if proof.ArInvoiceID == nil {
		return nil
	}
	invoices, err := lockArAllocationTargets(ctx, payment, nil)
	if err != nil {
		return err
	}
	index := slices.IndexFunc(invoices, func(invoice ArInvoiceOutstanding) bool { return invoice.ID == *proof.ArInvoiceID })
	if index < 0 || invoices[index].Balance.Sign() <= 0 {
		return nil
	}
	invoice := invoices[index]
	amount := invoice.Balance
	if amount.Cmp(payment.Amount) > 0 {
		amount = payment.Amount
	}
	_, err = AllocateArPayment(ctx, actor, payment.PropertyID, payment.CompanyID, payment.ID, map[int64]string{invoice.ID: amount.String()})
	return err
}
