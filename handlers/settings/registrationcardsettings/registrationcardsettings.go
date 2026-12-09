package registrationcardsettings

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/ledger"
	"app/guards"
	"app/models"
)

type TermsForm struct {
	DocumentID     int64  `json:"document_id"`
	Locale         string `json:"locale"`
	Title          string `json:"title"`
	Body           string `json:"body"`
	ChecklistLines string `json:"checklist_lines"`
}

func (f *TermsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Body, rule.Required, rule.Max(5000)),
		rule.Field(&f.ChecklistLines, rule.Required, rule.Max(3000)),
	)
}

func Edit(r *web.Request) *web.Response {
	prop := guards.CurrentProperty(r)
	if err := ledger.SeedDefaultRegistrationTerms(r, prop); err != nil {
		return web.Fail(err)
	}
	docs, err := ledger.ListTermsDocuments(r, prop.ID, models.TermsKindRegistration)
	if err != nil {
		return web.Fail(err)
	}
	selectedDoc := pickSelectedDocument(docs, r.URL.Query().Get("document_id"))
	loc := models.LocaleEnglish
	if parsed, ok := models.ParseLocale(r.URL.Query().Get("locale")); ok {
		loc = parsed
	}
	terms, items, err := latestTermsForDocLocale(r, selectedDoc.ID, loc)
	if err != nil {
		return web.Fail(err)
	}
	lines := make([]string, len(items))
	for i, item := range items {
		lines[i] = item.Label
	}
	baseURL := "/p/" + prop.Code + "/settings/registration-card"
	return inertia.Render("Settings/RegistrationCard", inertia.Props{
		"documents":         docs,
		"document":          selectedDoc,
		"locale":            string(loc),
		"locales":           models.LocaleOptions(),
		"terms":             terms,
		"checklistLines":    strings.Join(lines, "\n"),
		"baseUrl":           baseURL,
		"updateUrl":         baseURL,
		"createDocumentUrl": baseURL + "/documents",
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[TermsForm]()
	if err != nil {
		return web.Fail(err)
	}
	prop := guards.CurrentProperty(r)
	loc := models.LocaleEnglish
	if strings.TrimSpace(form.Locale) != "" {
		parsed, ok := models.ParseLocale(form.Locale)
		if !ok {
			return web.Invalid("locale", ledger.ErrTermsLocaleInvalid.Error())
		}
		loc = parsed
	}
	docID := form.DocumentID
	if docID == 0 {
		def, err := ledger.ActiveRegistrationTerms(r, prop)
		if err != nil {
			return web.Fail(err)
		}
		docID = def.Document.ID
	}
	items := strings.Split(strings.ReplaceAll(form.ChecklistLines, "\r\n", "\n"), "\n")

	if _, err := ledger.PublishRegistrationTerms(r, prop, models.CurrentUser(r), docID, loc, form.Title, form.Body, items); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if errors.Is(err, ledger.ErrTermsEmpty) {
			return web.Invalid("checklist_lines", err.Error())
		}
		if errors.Is(err, ledger.ErrTermsLocaleInvalid) {
			return web.Invalid("locale", err.Error())
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Registration card terms updated.")
	target := "/p/" + prop.Code + "/settings/registration-card"
	if form.DocumentID > 0 || form.Locale != "" {
		target = fmt.Sprintf("%s?document_id=%d&locale=%s", target, docID, loc)
	}
	return web.Redirect(target)
}

func pickSelectedDocument(docs []models.TermsDocument, rawID string) models.TermsDocument {
	if id, err := strconv.ParseInt(strings.TrimSpace(rawID), 10, 64); err == nil && id > 0 {
		for _, d := range docs {
			if d.ID == id {
				return d
			}
		}
	}
	return docs[0]
}

func latestTermsForDocLocale(r *web.Request, docID int64, loc models.Locale) (models.RegistrationCardTerms, []models.RegistrationCardTermItem, error) {
	terms, err := model.Query[models.RegistrationCardTerms]().
		WhereEq("terms_document_id", docID).WhereEq("locale", string(loc)).
		OrderByDesc("version").First(r)
	if db.IsNotFound(err) {
		return models.RegistrationCardTerms{TermsDocumentID: docID, Locale: string(loc)}, nil, nil
	}
	if err != nil {
		return models.RegistrationCardTerms{}, nil, err
	}
	items, err := model.Query[models.RegistrationCardTermItem]().
		WhereEq("terms_id", terms.ID).OrderBy("position").OrderBy("id").Get(r)
	return terms, items, err
}
