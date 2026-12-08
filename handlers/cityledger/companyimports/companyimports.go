package companyimports

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"

	"go.laravel.com/web"

	"app/actions/access"
	"app/actions/core"
	"app/integrations/staffsheet"
	"app/models"
)

const maxFileBytes = 1 << 20

var detailedColumns = map[string]bool{
	"brn": true, "tin": true, "sst": true, "address_line1": true, "address_line2": true,
	"city": true, "postcode": true, "state": true, "country": true,
}

type importForm struct {
	File *web.Upload `json:"file"`
}

type previewRow struct {
	PortalEmail            string            `json:"portal_email"`
	PortalCancelCutoffDays string            `json:"portal_cancel_cutoff_days"`
	Name                   string            `json:"name"`
	Type                   string            `json:"type"`
	Market                 string            `json:"market"`
	ContactEmail           string            `json:"contact_email"`
	ContactPhone           string            `json:"contact_phone"`
	CreditLimit            string            `json:"credit_limit"`
	PaymentTermsDays       string            `json:"payment_terms_days"`
	DirectBillEnabled      bool              `json:"direct_bill_enabled"`
	BRN                    string            `json:"brn"`
	TIN                    string            `json:"tin"`
	SSTRegistrationNumber  string            `json:"sst_registration_number"`
	BillingAddressLine1    string            `json:"billing_address_line1"`
	BillingAddressLine2    string            `json:"billing_address_line2"`
	BillingCity            string            `json:"billing_city"`
	BillingPostalCode      string            `json:"billing_postal_code"`
	BillingStateCode       string            `json:"billing_state_code"`
	BillingCountryCode     string            `json:"billing_country_code"`
	Problems               map[string]string `json:"problems"`
}

func Store(r *web.Request) *web.Response {
	form, err := r.Bind[importForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.File == nil || form.File.Size > maxFileBytes {
		return web.Invalid("file", "Choose a CSV or XLSX file up to 1 MB.")
	}
	rawRows, err := readUpload(form.File)
	if err != nil {
		return web.Invalid("file", err.Error())
	}
	mode, preview, err := buildPreview(rawRows)
	if err != nil {
		return web.Invalid("file", err.Error())
	}
	return web.JSON(map[string]any{"mode": mode, "rows": preview}).WithHeader("Cache-Control", "private, no-store")
}

func readUpload(upload *web.Upload) ([][]string, error) {
	file, err := upload.Open()
	if err != nil {
		return nil, errors.New("The file could not be opened.")
	}
	defer file.Close()
	switch strings.ToLower(path.Ext(upload.Name)) {
	case ".csv":
		return readCSV(io.LimitReader(file, maxFileBytes+1))
	case ".xlsx":
		raw, err := io.ReadAll(io.LimitReader(file, maxFileBytes+1))
		if err != nil || len(raw) > maxFileBytes {
			return nil, errors.New("The workbook could not be read.")
		}
		rows, err := staffsheet.Read(raw, access.MaxCompanyBulkRows+1)
		if err != nil {
			if strings.Contains(err.Error(), "more than") {
				return nil, fmt.Errorf("The file has more than %d rows.", access.MaxCompanyBulkRows)
			}
			return nil, errors.New("Use an XLSX workbook with up to 200 rows on the first sheet.")
		}
		return rows, nil
	default:
		return nil, errors.New("Choose a CSV or XLSX file.")
	}
}

func readCSV(r io.Reader) ([][]string, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = -1
	rows := make([][]string, 0)
	for {
		row, err := reader.Read()
		if errors.Is(err, io.EOF) {
			return rows, nil
		}
		if err != nil {
			return nil, errors.New("Check the CSV's commas and quotes.")
		}
		if strings.TrimSpace(strings.Join(row, "")) == "" {
			continue
		}
		if len(rows) >= access.MaxCompanyBulkRows+1 {
			return nil, fmt.Errorf("The file has more than %d rows.", access.MaxCompanyBulkRows)
		}
		rows = append(rows, row)
	}
}

func buildPreview(rows [][]string) (string, []previewRow, error) {
	if len(rows) == 0 {
		return "", nil, errors.New("The first row must have a name column. Download the template to see every column.")
	}
	columns := map[string]int{}
	mode := "simple"
	for i, header := range rows[0] {
		key := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(header, "\ufeff")))
		if key == "" {
			continue
		}
		columns[key] = i
		if detailedColumns[key] {
			mode = "detailed"
		}
	}
	if _, ok := columns["name"]; !ok {
		return "", nil, errors.New("The first row must have a name column. Download the template to see every column.")
	}
	result := make([]previewRow, 0, len(rows)-1)
	for _, fields := range rows[1:] {
		result = append(result, parsePreviewRow(fields, columns))
	}
	return mode, result, nil
}

func parsePreviewRow(fields []string, cols map[string]int) previewRow {
	val := func(key string) string {
		idx, ok := cols[key]
		if !ok || idx >= len(fields) {
			return ""
		}
		return strings.TrimSpace(fields[idx])
	}
	problems := map[string]string{}
	row := previewRow{
		PortalEmail:            strings.ToLower(val("portal_email")),
		PortalCancelCutoffDays: val("portal_cancel_cutoff_days"),
		Name:                   val("name"),
		ContactEmail:           strings.ToLower(val("email")),
		ContactPhone:           val("phone"),
		CreditLimit:            val("credit_limit"),
		PaymentTermsDays:       val("terms_days"),
		DirectBillEnabled:      true,
		BRN:                    val("brn"),
		TIN:                    val("tin"),
		SSTRegistrationNumber:  val("sst"),
		BillingAddressLine1:    val("address_line1"),
		BillingAddressLine2:    val("address_line2"),
		BillingCity:            val("city"),
		BillingPostalCode:      val("postcode"),
		BillingStateCode:       val("state"),
		Problems:               problems,
	}
	parseLenientFields(&row, val("type"), val("market"), val("direct_billing"), val("country"))
	return row
}

func parseLenientFields(row *previewRow, rawType, rawMarket, rawDirect, rawCountry string) {
	if rawType != "" {
		if parsed, ok := models.ParseCompanyType(rawType); ok {
			row.Type = string(parsed)
		} else {
			row.Problems["type"] = fmt.Sprintf("Unknown type %q.", rawType)
		}
	}
	if rawMarket != "" {
		if parsed, ok := models.ParseCompanyMarket(rawMarket); ok {
			row.Market = string(parsed)
		} else {
			row.Problems["market"] = fmt.Sprintf("Unknown market %q. Write local or international.", rawMarket)
		}
	}
	if rawDirect != "" {
		switch strings.ToLower(rawDirect) {
		case "yes", "true", "1", "y":
			row.DirectBillEnabled = true
		case "no", "false", "0", "n":
			row.DirectBillEnabled = false
		default:
			row.Problems["direct_bill_enabled"] = "Write yes or no."
		}
	}
	if rawCountry != "" {
		if code, ok := core.FindCountryCode(rawCountry); ok {
			row.BillingCountryCode = code
		} else {
			row.Problems["billing_country_code"] = fmt.Sprintf("Unknown country %q.", rawCountry)
		}
	}
}
