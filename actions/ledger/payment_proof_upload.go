package ledger

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"path"
	"strings"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/storage"
	"go.laravel.com/str"

	"app/actions/core"
	"app/models"
)

const MaxPaymentProofBytes = 10 << 20

var (
	ErrProofFile             = errors.New("Upload a JPG, PNG, WEBP or PDF up to 10 MB.")
	ErrProofBankAccount      = errors.New("Choose an active account for this property.")
	ErrProofBankRequired     = errors.New("Choose the account you paid into.")
	ErrProofCompanySuspended = errors.New("Your company cannot send a payment proof while suspended. Contact the property.")
	ErrProofBookingClosed    = errors.New("This booking is closed. Contact the property.")
	ErrProofNothingDue       = errors.New("There is nothing left to pay on this booking.")
	ErrProofPayPerBooking    = errors.New("Your company pays per booking. Send the proof on the booking.")
	ErrProofReference        = errors.New("Use at most 100 characters for the bank reference.")
)

type PaymentProofUpload struct {
	Amount        string
	Reference     *string
	BankAccountID *int64
	FileName      string
	Data          []byte
}

func SubmitPaymentProof(ctx context.Context, prop *models.Property, actor *models.User, companyID int64, groupID *int64, input PaymentProofUpload) (models.PaymentProof, error) {
	proof, err := prepareProofUpload(prop.ID, actor.ID, input)
	if err != nil {
		return models.PaymentProof{}, err
	}
	stored := false
	saved, err := db.TransactionValue(ctx, func(ctx context.Context) (models.PaymentProof, error) {
		if err := assignProofTarget(ctx, prop, actor.ID, companyID, groupID, &proof); err != nil {
			return models.PaymentProof{}, err
		}
		account, err := proofBankAccount(ctx, prop.ID, input.BankAccountID)
		if err != nil {
			return models.PaymentProof{}, err
		}
		proof.BankAccountID = account
		if err := storage.Use("local").Put(ctx, proof.FilePath, input.Data); err != nil {
			return models.PaymentProof{}, err
		}
		stored = true
		if err := model.Create(ctx, &proof); err != nil {
			return models.PaymentProof{}, err
		}
		return proof, logProofSubmitted(ctx, prop, actor, proof)
	})
	var committed *db.AfterCommitError
	if errors.As(err, &committed) {
		slog.ErrorContext(ctx, "Notify staff about a submitted payment slip", "proof_id", proof.ID, "error", committed)
		return proof, nil
	}
	if err != nil && stored {
		_ = storage.Use("local").Delete(context.WithoutCancel(ctx), proof.FilePath)
	}
	return saved, err
}

func prepareProofUpload(propertyID, userID int64, input PaymentProofUpload) (models.PaymentProof, error) {
	amount, err := parseArAmount(input.Amount)
	if err != nil || amount.Cmp(numeric.MustParse("9999999999.99")) > 0 {
		return models.PaymentProof{}, ErrAmountInvalid
	}
	ref := core.TrimOptional(input.Reference)
	if ref != nil && utf8.RuneCountInString(*ref) > 100 {
		return models.PaymentProof{}, ErrProofReference
	}
	name := path.Base(strings.ReplaceAll(input.FileName, "\\", "/"))
	ext := strings.ToLower(path.Ext(name))
	mime := http.DetectContentType(input.Data)
	valid := (mime == "image/jpeg" && (ext == ".jpg" || ext == ".jpeg")) ||
		(mime == "image/png" && ext == ".png") || (mime == "image/webp" && ext == ".webp") ||
		(mime == "application/pdf" && ext == ".pdf")
	if !valid || len(input.Data) > MaxPaymentProofBytes || utf8.RuneCountInString(name) > 255 {
		return models.PaymentProof{}, ErrProofFile
	}
	return models.PaymentProof{
		PropertyID: propertyID, UploadedBy: userID, Amount: amount, Reference: ref,
		FilePath: fmt.Sprintf("private/payment-proofs/%d/%s%s", propertyID, str.UUID(), ext),
		FileName: name, FileMime: mime, FileSize: int64(len(input.Data)), Status: models.PaymentProofSubmitted,
	}, nil
}

func proofBankAccount(ctx context.Context, propertyID int64, selected *int64) (*int64, error) {
	ids, err := db.Select[int64](ctx, `select id from property_bank_accounts where property_id = ?
		and active and deleted_at is null order by id for share`, propertyID)
	if err != nil {
		return nil, err
	}
	if selected != nil {
		for _, id := range ids {
			if *selected == id {
				return selected, nil
			}
		}
		return nil, ErrProofBankAccount
	}
	switch len(ids) {
	case 0:
		return nil, nil
	case 1:
		return &ids[0], nil
	default:
		return nil, ErrProofBankRequired
	}
}

func assignProofTarget(ctx context.Context, prop *models.Property, userID, companyID int64, groupID *int64, proof *models.PaymentProof) error {
	company, err := db.SelectOne[models.Company](ctx, `select c.* from companies c join company_users l
		on l.property_id = c.property_id and l.company_id = c.id
		where c.property_id = ? and c.id = ? and l.user_id = ? and l.status = ? for share of c,l`,
		prop.ID, companyID, userID, models.CompanyUserActive)
	if err != nil {
		return err
	}
	if company.Status == models.CompanySuspended {
		return ErrProofCompanySuspended
	}
	if groupID == nil {
		return assignAccountSlip(ctx, company, proof)
	}
	group, err := LockStayGroup(ctx, prop.ID, *groupID)
	if err != nil {
		return err
	}
	if group.CompanyID == nil || *group.CompanyID != company.ID {
		return &db.NotFoundError{}
	}
	folio, invoice, err := bookingProofTarget(ctx, company, group.ID)
	if err != nil {
		return err
	}
	if invoice != nil {
		proof.CompanyID, proof.ArInvoiceID = &company.ID, invoice
		return nil
	}
	if folio == nil {
		return ErrProofBookingClosed
	}
	bill, err := BuildAgentBill(ctx, prop, group)
	if err != nil {
		return err
	}
	if bill.Agent.Total.Cmp(bill.Paid) <= 0 {
		return ErrProofNothingDue
	}
	proof.StayGroupID = groupID
	return nil
}

func assignAccountSlip(ctx context.Context, company models.Company, proof *models.PaymentProof) error {
	if !company.DirectBillEnabled {
		open, err := OpenArInvoices(ctx, company.PropertyID, company.ID)
		if err != nil {
			return err
		}
		if len(open) == 0 {
			return ErrProofPayPerBooking
		}
	}
	proof.CompanyID = &company.ID
	return nil
}

func bookingProofTarget(ctx context.Context, company models.Company, groupID int64) (*int64, *int64, error) {
	folioID, err := db.SelectOne[int64](ctx, `
		select f.id from folios f left join stays s on s.property_id = f.property_id and s.id = f.stay_id
		where f.property_id = ? and f.payer_company_id = ? and f.status = 'open'
		  and (f.master_stay_group_id = ? or f.third_party_stay_group_id = ? or s.stay_group_id = ?)
		order by f.master_stay_group_id nulls last, f.id limit 1`, company.PropertyID, company.ID, groupID, groupID, groupID)
	if !db.IsNotFound(err) {
		return &folioID, nil, err
	}
	invoiceID, err := db.SelectOne[int64](ctx, `
		select a.id from ar_invoices a join folios f on f.property_id = a.property_id and f.id = a.folio_id
		left join stays s on s.property_id = f.property_id and s.id = f.stay_id
		where a.property_id = ? and a.company_id = ? and a.type = 'invoice' and a.status = 'open'
		  and (f.master_stay_group_id = ? or f.third_party_stay_group_id = ? or s.stay_group_id = ?)
		order by a.due_on, a.id limit 1`, company.PropertyID, company.ID, groupID, groupID, groupID)
	if db.IsNotFound(err) {
		return nil, nil, nil
	}
	return nil, &invoiceID, err
}

func logProofSubmitted(ctx context.Context, prop *models.Property, actor *models.User, proof models.PaymentProof) error {
	if err := core.LogActivity(ctx, &prop.ID, actor, "payment_proof.submitted", "payment_proof", proof.ID, nil); err != nil {
		return err
	}
	if proof.CompanyID != nil {
		return notifyPaymentSlipReceived(ctx, prop, actor, proof)
	}
	return nil
}

func PortalBookingProofAvailable(ctx context.Context, company models.Company, groupID int64, left numeric.Decimal) (bool, error) {
	if company.Status != models.CompanyActive {
		return false, nil
	}
	folio, invoice, err := bookingProofTarget(ctx, company, groupID)
	return invoice != nil || (folio != nil && left.Sign() > 0), err
}
