package reports

import (
	"context"
	"encoding/csv"
	"errors"
	"io"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

var (
	ErrReportDateInvalid = errors.New("enter valid dates in YYYY-MM-DD format")
	ErrReportDateOrder   = errors.New("end date cannot be before start date")
	ErrReportRangeTooBig = errors.New("selected date range exceeds the maximum allowed window")
)

type GuestReportIdentity struct {
	DocType        string
	Number         string
	IssuingCountry string
}

func ParseReportDateRange(fromRaw, toRaw string, defaultFrom, defaultTo date.Date, maxDays int) (date.Date, date.Date, error) {
	from, to := defaultFrom, defaultTo
	if strings.TrimSpace(fromRaw) != "" {
		d, err := date.Parse(strings.TrimSpace(fromRaw))
		if err != nil {
			return date.Date{}, date.Date{}, ErrReportDateInvalid
		}
		from = d
	}
	if strings.TrimSpace(toRaw) != "" {
		d, err := date.Parse(strings.TrimSpace(toRaw))
		if err != nil {
			return date.Date{}, date.Date{}, ErrReportDateInvalid
		}
		to = d
	}
	if to.Before(from) {
		return date.Date{}, date.Date{}, ErrReportDateOrder
	}
	if from.DaysUntil(to)+1 > maxDays {
		return date.Date{}, date.Date{}, ErrReportRangeTooBig
	}
	return from, to, nil
}

// SanitizeCSVCell preserves the cell text and neutralises a spreadsheet formula or control prefix.
// plainNumber matches money and counts such as -50.00, which are not formulas.
var plainNumber = regexp.MustCompile(`^-?[0-9]+(\.[0-9]+)?$`)

func SanitizeCSVCell(s string) string {
	if plainNumber.MatchString(s) {
		return s
	}
	prefix := strings.TrimLeft(s, " ")
	if prefix != "" && strings.ContainsRune("=+-@\t\r", rune(prefix[0])) {
		return "'" + s
	}
	return s
}

func StreamSanitizedCSV(w io.Writer, headers []string, rows [][]string) error {
	columns := make([]Column, len(headers))
	for i, header := range headers {
		columns[i].Label = header
	}
	return StreamReportCSV(w, []Section{{Columns: columns, Rows: rows}})
}

func StreamReportCSV(w io.Writer, sections []Section) error {
	if _, err := w.Write([]byte("\xef\xbb\xbf")); err != nil {
		return err
	}
	writer := csv.NewWriter(w)
	for i, section := range sections {
		if err := writeCSVSection(writer, section, i > 0); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}

func writeCSVSection(writer *csv.Writer, section Section, separator bool) error {
	if separator {
		if err := writer.Write(nil); err != nil {
			return err
		}
	}
	if section.Title != "" {
		if err := writer.Write([]string{SanitizeCSVCell(section.Title)}); err != nil {
			return err
		}
	}
	headers := make([]string, len(section.Columns))
	for i, c := range section.Columns {
		headers[i] = c.Label
	}
	if err := writeCSVRow(writer, headers); err != nil {
		return err
	}
	for _, row := range section.Rows {
		if err := writeCSVRow(writer, row); err != nil {
			return err
		}
	}
	if section.Totals != nil {
		if err := writeCSVRow(writer, section.Totals); err != nil {
			return err
		}
	}
	if section.Note != "" {
		return writeCSVRow(writer, []string{section.Note})
	}
	return nil
}

func writeCSVRow(writer *csv.Writer, row []string) error {
	safe := make([]string, len(row))
	for i, c := range row {
		safe[i] = SanitizeCSVCell(c)
	}
	return writer.Write(safe)
}

func LoadPropertyLocation(ctx context.Context, propertyID int64) (*time.Location, string) {
	tz := "Asia/Kuala_Lumpur"
	if setting, err := core.EnsurePropertySettings(ctx, propertyID); err == nil && strings.TrimSpace(setting.TimeZone) != "" {
		tz = strings.TrimSpace(setting.TimeZone)
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc, _ = time.LoadLocation("Asia/Kuala_Lumpur")
		if loc == nil {
			loc = time.UTC
		}
		tz = loc.String()
	}
	return loc, tz
}

func FormatTimeInLocation(t *time.Time, loc *time.Location) string {
	if t == nil {
		return ""
	}
	return t.In(loc).Format("2006-01-02 15:04")
}

func IsForeignNationality(code *string, propertyCountry string) bool {
	if code == nil {
		return false
	}
	c := strings.ToUpper(strings.TrimSpace(*code))
	if c == "" {
		return false
	}
	prop := strings.ToUpper(strings.TrimSpace(propertyCountry))
	if prop == "" {
		prop = "MY"
	}
	return c != prop
}

func LoadGuestReportIdentities(ctx context.Context, propertyID int64, guestIDs []int64, decrypt bool) (map[int64]GuestReportIdentity, error) {
	out := make(map[int64]GuestReportIdentity)
	unique := core.DedupePositiveIDs(guestIDs)
	if len(unique) == 0 {
		return out, nil
	}

	docs, err := db.Select[models.GuestIdentityDocument](ctx, `
		select * from guest_identity_documents
		where property_id = ? and guest_id = any(?)
		order by case when doc_type = 'passport' then 0 else 1 end asc, created_at desc, id desc
	`, propertyID, unique)
	if err != nil {
		return nil, err
	}

	for _, d := range docs {
		if _, exists := out[d.GuestID]; exists {
			continue
		}
		num := d.MaskedNumber()
		if decrypt && d.NumberEncrypted != "" {
			if plain, decErr := crypt.DecryptString(ctx, d.NumberEncrypted); decErr == nil && plain != "" {
				num = d.DocType.FormatNumber(plain)
			}
		}
		issuing := ""
		if d.IssuingCountryCode != nil {
			issuing = strings.ToUpper(strings.TrimSpace(*d.IssuingCountryCode))
		}
		out[d.GuestID] = GuestReportIdentity{
			DocType:        d.DocType.Label(),
			Number:         num,
			IssuingCountry: issuing,
		}
	}
	return out, nil
}

// LogReportExport logs every legal report export without ever storing document numbers or guest PII.
func LogReportExport(
	ctx context.Context,
	prop *models.Property,
	actor *models.User,
	reportKey string,
	from, to date.Date,
	rowCount int,
	decryptedDocs bool,
	extra map[string]any,
) error {
	props := map[string]any{
		"report":              reportKey,
		"from":                from.String(),
		"to":                  to.String(),
		"row_count":           rowCount,
		"decrypted_documents": decryptedDocs,
	}
	for k, v := range extra {
		props[k] = v
	}
	return core.LogActivity(ctx, new(prop.ID), actor, "report.exported", "property", prop.ID, props)
}

func QueryTourismTaxByStay(ctx context.Context, propertyID int64, from, to date.Date) (map[int64]numeric.Decimal, error) {
	type stayTaxRow struct {
		StayID int64           `db:"stay_id"`
		Amount numeric.Decimal `db:"amount"`
	}
	rows, err := db.Select[stayTaxRow](ctx, `
		select f.stay_id, coalesce(sum(fl.amount), 0) as amount
		from folio_lines fl
		join folios f on f.id = fl.folio_id
		left join folio_lines orig on orig.id = fl.reversal_of_id
		join taxes t on t.property_id = f.property_id
		  and t.foreign_guests_only = true
		  and (
		      fl.tax_id = t.id
		      or (fl.tax_id is null and coalesce(orig.idempotency_key, fl.idempotency_key) like ('%:tax:' || t.id::text))
		  )
		where f.property_id = ? and f.status <> 'voided'
		  and fl.kind = 'tax'
		  and fl.posting_date >= ? and fl.posting_date <= ?
		group by f.stay_id
	`, propertyID, from, to)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]numeric.Decimal, len(rows))
	for _, r := range rows {
		out[r.StayID] = r.Amount.Round(2)
	}
	return out, nil
}

func formatGuestAddress(g models.Guest) string {
	parts := make([]string, 0, 3)
	for _, p := range []*string{g.AddressLine1, g.City, g.CountryCode} {
		if p != nil && strings.TrimSpace(*p) != "" {
			parts = append(parts, strings.TrimSpace(*p))
		}
	}
	return strings.Join(parts, ", ")
}

func derefTrim(s *string) string {
	if s == nil {
		return ""
	}
	return strings.TrimSpace(*s)
}
