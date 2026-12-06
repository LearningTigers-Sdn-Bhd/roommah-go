package partnerpropertybatches

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net/mail"
	"strconv"
	"strings"
	"unicode/utf8"

	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions/platform"
	"app/actions/reports"
	"app/guards"
	"app/models"
)

type bulkForm struct {
	Rows string `json:"rows"`
}

func (f *bulkForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Rows, rule.Required, rule.Max(200000)))
}

func Store(r *web.Request) *web.Response {
	partner := guards.CurrentPartner(r)
	var id int64
	if partner != nil {
		id = partner.ID
	} else {
		id, _ = strconv.ParseInt(r.PathValue("partner"), 10, 64)
	}
	form, err := r.Validate[bulkForm]()
	if err != nil {
		return web.Fail(err)
	}
	rows, err := parseOwners(form.Rows)
	if err != nil {
		return web.Invalid("rows", err.Error())
	}
	credentials, err := platform.CreatePartnerPropertyOwners(r, models.CurrentUser(r), id, rows)
	if errors.Is(err, platform.ErrPartnerCannotCreate) {
		return web.Abortf(403, "%s", err)
	}
	if errors.Is(err, platform.ErrPartnerEmailInUse) {
		return web.Invalid("rows", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	return download(r, credentials)
}

func parseOwners(raw string) ([]platform.PropertyOwnerRow, error) {
	reader := csv.NewReader(strings.NewReader(raw))
	reader.FieldsPerRecord = 3
	header, err := reader.Read()
	if err != nil || strings.Join(header, ",") != "property,owner,email" {
		return nil, errors.New("start the CSV with property,owner,email")
	}
	rows := make([]platform.PropertyOwnerRow, 0)
	seen := make(map[string]bool)
	for {
		fields, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil || len(rows) >= 200 {
			return nil, errors.New("provide at most 200 rows with three CSV columns each")
		}
		row := platform.PropertyOwnerRow{Property: strings.TrimSpace(fields[0]), Name: strings.TrimSpace(fields[1]), Email: strings.ToLower(strings.TrimSpace(fields[2]))}
		address, err := mail.ParseAddress(row.Email)
		if err != nil || address.Address != row.Email || len(row.Email) > 255 || seen[row.Email] ||
			row.Property == "" || utf8.RuneCountInString(row.Property) > 200 || row.Name == "" || utf8.RuneCountInString(row.Name) > 200 {
			return nil, fmt.Errorf("row %d needs a property name, owner name and unique valid email", len(rows)+2)
		}
		seen[row.Email] = true
		rows = append(rows, row)
	}
	if len(rows) == 0 {
		return nil, errors.New("add at least one property and owner")
	}
	return rows, nil
}

func download(r *web.Request, credentials []platform.TemporaryOwnerPassword) *web.Response {
	loginURL := urls.To(r, "/login")
	rows := make([][]string, 0, len(credentials))
	for _, item := range credentials {
		rows = append(rows, []string{item.Code, item.Name, item.Email, item.Password, item.ExpiresAt.UTC().Format("2006-01-02 15:04 UTC"), loginURL})
	}
	return web.Stream(func(w io.Writer) error {
		return reports.StreamSanitizedCSV(w, []string{"Property code", "Owner", "Email", "Temporary password", "Expires", "Sign-in URL"}, rows)
	}).WithHeader("Content-Type", "text/csv; charset=utf-8").
		WithHeader("Content-Disposition", `attachment; filename="roommah-owner-passwords.csv"`).
		WithHeader("Cache-Control", "private, no-store")
}
