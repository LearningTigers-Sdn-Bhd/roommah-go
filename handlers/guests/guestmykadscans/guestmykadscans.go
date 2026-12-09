package guestmykadscans

import (
	"errors"
	"io"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type MyKadScanForm struct {
	Name            string         `json:"name"`
	ICNumber        string         `json:"ic_number"`
	DateOfBirth     *date.Date     `json:"date_of_birth"`
	Gender          *models.Gender `json:"gender"`
	NationalityCode *string        `json:"nationality_code"`
	AddressLine1    *string        `json:"address_line1"`
	AddressLine2    *string        `json:"address_line2"`
	City            *string        `json:"city"`
	State           *string        `json:"state"`
	PostalCode      *string        `json:"postal_code"`
	CountryCode     *string        `json:"country_code"`
	PhotoBase64     string         `json:"photo_base64"`
	FrontScan       *web.Upload    `json:"front_scan"`
	KeepExisting    bool           `json:"keep_existing"`
}

func (f *MyKadScanForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ICNumber, rule.Required, rule.Max(32)),
		rule.Field(&f.Name, rule.Max(200)),
		rule.Field(&f.FrontScan, rule.Mimes("image/jpeg", "image/png", "image/webp"), rule.Max(ledger.MaxMyKadPortraitBytes/1024)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[MyKadScanForm]()
	if err != nil {
		return web.Fail(err)
	}
	input, resp := buildMyKadInput(form)
	if resp != nil {
		return resp
	}
	prop := guards.CurrentProperty(r)
	res, err := ledger.IngestDeskMyKadScan(r, prop, models.CurrentUser(r), input)
	if err != nil {
		return mapMyKadError(err)
	}
	status := http.StatusOK
	if res.Created {
		status = http.StatusCreated
	}
	return mykadJSONResponse(res, status)
}

func Update(r *web.Request) *web.Response {
	guestID, err := r.PathInt("guest")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[MyKadScanForm]()
	if err != nil {
		return web.Fail(err)
	}
	input, resp := buildMyKadInput(form)
	if resp != nil {
		return resp
	}
	prop := guards.CurrentProperty(r)
	res, err := ledger.ApplyMyKadScanToGuest(r, prop, models.CurrentUser(r), guestID, input)
	if err != nil {
		return mapMyKadError(err)
	}
	return mykadJSONResponse(res, http.StatusOK)
}

func buildMyKadInput(form MyKadScanForm) (ledger.MyKadScanInput, *web.Response) {
	portrait, mime, err := extractPortrait(form)
	if err != nil {
		return ledger.MyKadScanInput{}, web.Invalid("photo_base64", err.Error())
	}
	return ledger.MyKadScanInput{
		Name:            form.Name,
		ICNumber:        form.ICNumber,
		DateOfBirth:     form.DateOfBirth,
		Gender:          form.Gender,
		NationalityCode: form.NationalityCode,
		AddressLine1:    form.AddressLine1,
		AddressLine2:    form.AddressLine2,
		City:            form.City,
		State:           form.State,
		PostalCode:      form.PostalCode,
		CountryCode:     form.CountryCode,
		Portrait:        portrait,
		PortraitMime:    mime,
		KeepExisting:    form.KeepExisting,
	}, nil
}

func extractPortrait(form MyKadScanForm) ([]byte, string, error) {
	if form.FrontScan != nil {
		file, err := form.FrontScan.Open()
		if err != nil {
			return nil, "", ledger.ErrMyKadPortraitInvalid
		}
		defer file.Close()
		data, err := io.ReadAll(io.LimitReader(file, ledger.MaxMyKadPortraitBytes+1))
		if err != nil || len(data) == 0 || len(data) > ledger.MaxMyKadPortraitBytes {
			return nil, "", ledger.ErrMyKadPortraitInvalid
		}
		return data, http.DetectContentType(data), nil
	}
	if form.PhotoBase64 != "" {
		return ledger.DecodeMyKadPortrait(form.PhotoBase64)
	}
	return nil, "", nil
}

func mykadJSONResponse(res ledger.MyKadScanResult, status int) *web.Response {
	return web.JSON(map[string]any{
		"matched": res.Matched,
		"created": res.Created,
		"guest":   res.Guest,
		"document": map[string]any{
			"id":                   res.Document.ID,
			"doc_type":             res.Document.DocType,
			"masked_number":        res.Document.MaskedNumber(),
			"issuing_country_code": res.Document.IssuingCountryCode,
			"has_front_scan":       res.Document.HasFrontScan(),
		},
	}).WithStatus(status).WithHeader("Cache-Control", "no-store")
}

func mapMyKadError(err error) *web.Response {
	if conflict, ok := errors.AsType[ledger.MyKadMatchConflictError](err); ok {
		return web.JSON(map[string]any{
			"error": map[string]any{
				"code":       "multiple_guests_matched",
				"message":    conflict.Error(),
				"candidates": conflict.Candidates,
			},
		}).WithStatus(http.StatusConflict).WithHeader("Cache-Control", "no-store")
	}
	switch {
	case db.IsNotFound(err):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, ledger.ErrMyKadNameRequired):
		return web.Invalid("name", err.Error())
	case errors.Is(err, ledger.ErrIDDocNumberInvalid):
		return web.Invalid("ic_number", err.Error())
	case errors.Is(err, ledger.ErrGuestGenderInvalid):
		return web.Invalid("gender", err.Error())
	case errors.Is(err, ledger.ErrMyKadPortraitInvalid), errors.Is(err, ledger.ErrIDDocScanType):
		return web.Invalid("photo_base64", err.Error())
	case errors.Is(err, ledger.ErrGuestAnonymized), errors.Is(err, ledger.ErrGuestMerged):
		return web.Invalid("guest", err.Error())
	default:
		return web.Fail(err)
	}
}
