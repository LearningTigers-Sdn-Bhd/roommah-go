package guestprecheckindocs

import (
	"errors"
	"io"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/guestapp"
	"app/actions/ledger"
	"app/guards"
	"app/models"
)

const maxGuestScanBytes = 10 << 20

var guestScanMimes = []string{"image/jpeg", "image/png", "image/webp", "application/pdf"}

type GuestDocumentForm struct {
	DocType            models.IdentityDocumentType `json:"doc_type"`
	Number             string                      `json:"number"`
	IssuingCountryCode *string                     `json:"issuing_country_code"`
	ExpiresOn          *date.Date                  `json:"expires_on"`
	FrontScan          *web.Upload                 `json:"front_scan"`
	BackScan           *web.Upload                 `json:"back_scan"`
}

func (f *GuestDocumentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.DocType, rule.Required),
		rule.Field(&f.Number, rule.Required),
		rule.Field(&f.FrontScan, rule.Mimes(guestScanMimes...), rule.Max(maxGuestScanBytes/1024)),
		rule.Field(&f.BackScan, rule.Mimes(guestScanMimes...), rule.Max(maxGuestScanBytes/1024)),
	)
}

func Store(r *web.Request) *web.Response {
	gs := guards.CurrentGuestStay(r)
	form, err := r.Validate[GuestDocumentForm]()
	if err != nil {
		return web.Fail(err)
	}

	frontData, frontMime := readGuestUpload(form.FrontScan)
	backData, backMime := readGuestUpload(form.BackScan)

	_, err = guestapp.UploadGuestPreCheckInDocument(r, &gs.Property, gs.Stay, ledger.IdentityDocumentInput{
		DocType:            form.DocType,
		Number:             form.Number,
		IssuingCountryCode: form.IssuingCountryCode,
		ExpiresOn:          form.ExpiresOn,
		FrontScan:          frontData,
		FrontScanMime:      frontMime,
		BackScan:           backData,
		BackScanMime:       backMime,
	})
	if err != nil {
		if errors.Is(err, ledger.ErrIDDocTypeInvalid) || errors.Is(err, ledger.ErrIDDocNumberInvalid) ||
			errors.Is(err, ledger.ErrIDDocScanType) || errors.Is(err, guestapp.ErrCardAlreadySigned) ||
			errors.Is(err, ledger.ErrGuestAnonymized) {
			return web.Invalid("number", err.Error())
		}
		return web.Fail(err)
	}

	nextURL, err := urls.TemporarySignedRouteUntil(r, "guest.pre-check-in.show", gs.ExpiresAt, "code", gs.Property.Code, "stay", gs.Stay.ID)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Identity document uploaded securely.")
	return web.Redirect(nextURL)
}

func readGuestUpload(u *web.Upload) ([]byte, string) {
	if u == nil {
		return nil, ""
	}
	file, err := u.Open()
	if err != nil {
		return nil, ""
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxGuestScanBytes+1))
	if err != nil || len(data) == 0 || len(data) > maxGuestScanBytes {
		return nil, ""
	}
	return data, http.DetectContentType(data)
}
