package paymentproofs

import (
	"errors"
	"io"
	"io/fs"
	"mime"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type reviewForm struct {
	MethodID int64  `json:"payment_method_id"`
	Reason   string `json:"reason"`
}

func (f *reviewForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reason, rule.Max(500)))
}

func Store(r *web.Request) *web.Response { return review(r, true) }

func Update(r *web.Request) *web.Response { return review(r, false) }

func review(r *web.Request, accept bool) *web.Response {
	scope, id, ok := staffScope(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[reviewForm]()
	if err != nil {
		return web.Fail(err)
	}
	actor := models.CurrentUser(r)
	if accept {
		err = ledger.AcceptPaymentProof(r, guards.CurrentProperty(r), actor, scope, id, form.MethodID)
	} else {
		err = ledger.RejectPaymentProof(r, actor, scope, id, form.Reason)
	}
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, ledger.ErrProofRejectReason):
		return web.Invalid("reason", err.Error())
	case errors.Is(err, ledger.ErrMethodNotAvailable), errors.Is(err, ledger.ErrArPaymentMethodUnavailable):
		return web.Invalid("payment_method_id", err.Error())
	case errors.Is(err, ledger.ErrProofReviewed), errors.Is(err, ledger.ErrProofBookingClosed),
		errors.Is(err, ledger.ErrReferenceRequired), errors.Is(err, ledger.ErrArPaymentReferenceRequired):
		return web.Invalid("proof", err.Error())
	case err != nil:
		return web.Fail(err)
	}
	return web.Back()
}

func Show(r *web.Request) *web.Response {
	scope, id, ok := staffScope(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	return File(r, scope, id)
}

func File(r *web.Request, scope ledger.PaymentProofScope, id int64) *web.Response {
	proof, err := ledger.FindPaymentProof(r, scope, id)
	if err != nil {
		return web.Fail(err)
	}
	return Download(r, proof)
}

func Download(r *web.Request, proof models.PaymentProof) *web.Response {
	file, err := storage.Use("local").ReadStream(r, proof.FilePath)
	if errors.Is(err, fs.ErrNotExist) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.Stream(func(w io.Writer) error {
		defer file.Close()
		_, err := io.Copy(w, file)
		return err
	}).WithHeader("Cache-Control", "private, no-store").
		WithHeader("Content-Type", proof.FileMime).
		WithHeader("X-Content-Type-Options", "nosniff").
		WithHeader("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": proof.FileName}))
}

func staffScope(r *web.Request) (ledger.PaymentProofScope, int64, bool) {
	scope := ledger.PaymentProofScope{PropertyID: guards.CurrentProperty(r).ID}
	id, err := r.PathInt("proof")
	if err != nil || id <= 0 {
		return scope, 0, false
	}
	if r.PathValue("company") != "" {
		scope.CompanyID, err = r.PathInt("company")
		return scope, id, err == nil && scope.CompanyID > 0
	}
	scope.GroupID, err = r.PathInt("group")
	return scope, id, err == nil && scope.GroupID > 0
}
