package guestdocuments

import (
	"errors"
	"io"
	"net/http"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appmiddleware "app/middleware"
	"app/models"
)

type DocumentForm struct {
	DocType            models.IdentityDocumentType `json:"doc_type"`
	Number             string                      `json:"number"`
	IssuingCountryCode *string                     `json:"issuing_country_code"`
	ExpiresOn          *date.Date                  `json:"expires_on"`
	FrontScan          *web.Upload                 `json:"front_scan"`
	BackScan           *web.Upload                 `json:"back_scan"`
}

func (f *DocumentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.DocType, rule.Required),
		rule.Field(&f.Number, rule.Required),
		// MIME types only: rule.Mimes checks these against the file's bytes; extensions come from the client.
		rule.Field(&f.FrontScan, rule.Mimes(scanMimes...), rule.Max(maxScanBytes/1024)),
		rule.Field(&f.BackScan, rule.Mimes(scanMimes...), rule.Max(maxScanBytes/1024)),
	)
}

type maskedDoc struct {
	ID                 int64                       `json:"id"`
	DocType            models.IdentityDocumentType `json:"doc_type"`
	MaskedNumber       string                      `json:"masked_number"`
	IssuingCountryCode *string                     `json:"issuing_country_code"`
	ExpiresOn          *date.Date                  `json:"expires_on"`
	HasFrontScan       bool                        `json:"has_front_scan"`
	HasBackScan        bool                        `json:"has_back_scan"`
}

func Index(r *web.Request) *web.Response {
	guestID, err := r.PathInt("guest")
	if err != nil {
		return web.Fail(err)
	}
	prop := appmiddleware.CurrentProperty(r)
	if _, err := model.Query[models.Guest]().WhereEq("id", guestID).WhereEq("property_id", prop.ID).First(r); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	docs, err := model.Query[models.GuestIdentityDocument]().WhereEq("property_id", prop.ID).WhereEq("guest_id", guestID).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	out := make([]maskedDoc, len(docs))
	for i, d := range docs {
		out[i] = maskedDoc{
			ID:                 d.ID,
			DocType:            d.DocType,
			MaskedNumber:       d.MaskedNumber(),
			IssuingCountryCode: d.IssuingCountryCode,
			ExpiresOn:          d.ExpiresOn,
			HasFrontScan:       d.HasFrontScan(),
			HasBackScan:        d.HasBackScan(),
		}
	}

	return web.JSON(map[string]any{"documents": out})
}

func Store(r *web.Request) *web.Response {
	guestID, err := r.PathInt("guest")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[DocumentForm]()
	if err != nil {
		return web.Fail(err)
	}

	frontData, frontMime := readUpload(form.FrontScan)
	backData, backMime := readUpload(form.BackScan)

	prop := appmiddleware.CurrentProperty(r)
	_, err = actions.AddIdentityDocument(r, prop, models.CurrentUser(r), guestID, actions.IdentityDocumentInput{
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
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, actions.ErrIDDocTypeInvalid) || errors.Is(err, actions.ErrIDDocNumberInvalid) ||
			errors.Is(err, actions.ErrIDDocScanType) || errors.Is(err, actions.ErrGuestAnonymized) {
			return web.Invalid("number", err.Error())
		}
		return web.Fail(err)
	}

	return web.Redirect("/p/" + prop.Code + "/guests/" + strconv.FormatInt(guestID, 10))
}

func Destroy(r *web.Request) *web.Response {
	guestID, err := r.PathInt("guest")
	if err != nil {
		return web.Fail(err)
	}
	docID, err := r.PathInt("doc")
	if err != nil {
		return web.Fail(err)
	}
	prop := appmiddleware.CurrentProperty(r)
	if err := actions.DeleteIdentityDocument(r, prop, models.CurrentUser(r), guestID, docID); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	return web.Redirect("/p/" + prop.Code + "/guests/" + strconv.FormatInt(guestID, 10))
}

const maxScanBytes = 10 << 20

var scanMimes = []string{"image/jpeg", "image/png", "image/webp", "application/pdf"}

func readUpload(u *web.Upload) ([]byte, string) {
	if u == nil {
		return nil, ""
	}
	file, err := u.Open()
	if err != nil {
		return nil, ""
	}
	defer file.Close()

	// Read one byte past the limit so an oversized file is refused, not stored truncated.
	data, err := io.ReadAll(io.LimitReader(file, maxScanBytes+1))
	if err != nil || len(data) == 0 || len(data) > maxScanBytes {
		return nil, ""
	}
	// The MIME type comes from the bytes, never the client's header, so a disguised file is refused.
	return data, http.DetectContentType(data)
}
