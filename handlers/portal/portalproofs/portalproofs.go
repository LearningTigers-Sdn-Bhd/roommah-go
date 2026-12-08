package portalproofs

import (
	"errors"
	"io"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/handlers/folio/paymentproofs"
	"app/models"
)

type uploadForm struct {
	Amount        string      `json:"amount"`
	Reference     *string     `json:"reference"`
	BankAccountID *int64      `json:"bank_account_id"`
	File          *web.Upload `json:"file"`
}

func (f *uploadForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Amount, rule.Required),
		rule.Field(&f.Reference, rule.Max(100)),
		rule.Field(&f.File, rule.Required, rule.Max(ledger.MaxPaymentProofBytes/1024)),
	)
}

func Store(r *web.Request) *web.Response {
	scope, err := portalScope(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[uploadForm]()
	if err != nil {
		return web.Fail(err)
	}
	file, err := form.File.Open()
	if err != nil {
		return web.Invalid("file", ledger.ErrProofFile.Error())
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, ledger.MaxPaymentProofBytes+1))
	if err != nil {
		return web.Invalid("file", ledger.ErrProofFile.Error())
	}
	portal := guards.CurrentPortal(r)
	var groupID *int64
	if scope.GroupID != 0 {
		groupID = &scope.GroupID
	}
	_, err = ledger.SubmitPaymentProof(r, &portal.Property, models.CurrentUser(r), portal.Company.ID, groupID, ledger.PaymentProofUpload{
		Amount: form.Amount, Reference: form.Reference, BankAccountID: form.BankAccountID,
		FileName: form.File.Name, Data: data,
	})
	if err != nil {
		return uploadError(err)
	}
	inertia.Flash(r, "toast", "Payment proof received. The property will review it.")
	return web.Back()
}

func Show(r *web.Request) *web.Response {
	scope, err := portalScope(r)
	if err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("proof")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	if scope.GroupID == 0 {
		return paymentproofs.File(r, scope, id)
	}
	companyID := guards.CurrentPortal(r).Company.ID
	proof, err := ledger.PortalBookingProof(r, scope.PropertyID, companyID, scope.GroupID, id)
	if err != nil {
		return web.Fail(err)
	}
	return paymentproofs.Download(r, proof)
}

func portalScope(r *web.Request) (ledger.PaymentProofScope, error) {
	portal := guards.CurrentPortal(r)
	scope := ledger.PaymentProofScope{PropertyID: portal.Property.ID}
	if r.PathValue("group") == "" {
		scope.CompanyID = portal.Company.ID
		return scope, nil
	}
	id, err := r.PathInt("group")
	if err != nil {
		return scope, &db.NotFoundError{}
	}
	_, err = model.Query[models.StayGroup]().WhereEq("id", id).WhereEq("property_id", portal.Property.ID).
		WhereEq("company_id", portal.Company.ID).First(r)
	scope.GroupID = id
	return scope, err
}

func uploadError(err error) *web.Response {
	switch {
	case errors.Is(err, ledger.ErrProofFile):
		return web.Invalid("file", err.Error())
	case errors.Is(err, ledger.ErrAmountInvalid):
		return web.Invalid("amount", err.Error())
	case errors.Is(err, ledger.ErrProofBankAccount), errors.Is(err, ledger.ErrProofBankRequired):
		return web.Invalid("bank_account_id", err.Error())
	case errors.Is(err, ledger.ErrProofReference):
		return web.Invalid("reference", err.Error())
	case errors.Is(err, ledger.ErrProofBookingClosed), errors.Is(err, ledger.ErrProofNothingDue),
		errors.Is(err, ledger.ErrProofCompanySuspended), errors.Is(err, ledger.ErrProofPayPerBooking):
		return web.Invalid("proof", err.Error())
	default:
		return web.Fail(err)
	}
}
