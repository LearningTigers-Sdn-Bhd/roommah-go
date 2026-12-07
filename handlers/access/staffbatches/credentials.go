package staffbatches

import (
	"bytes"
	"fmt"
	"strings"

	"app/actions/access"
	"app/actions/reports"
	"app/integrations/pdfdoc"
	"app/integrations/staffsheet"
)

type outputFormat string

const (
	csvFormat  outputFormat = "csv"
	xlsxFormat outputFormat = "xlsx"
	pdfFormat  outputFormat = "pdf"
	copyFormat outputFormat = "text"
)

func (f outputFormat) valid() bool {
	return f == csvFormat || f == xlsxFormat || f == pdfFormat || f == copyFormat
}

func (f outputFormat) contentType() string {
	switch f {
	case csvFormat:
		return "text/csv; charset=utf-8"
	case xlsxFormat:
		return "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	case pdfFormat:
		return "application/pdf"
	default:
		return "text/plain; charset=utf-8"
	}
}

func (f outputFormat) credentials(property, login string, staff []access.StaffCredential) ([]byte, error) {
	header := []string{"Property code", "Name", "Email", "Role", "Temporary password", "Expires", "Sign-in URL"}
	rows := make([][]string, 0, len(staff))
	for _, credential := range staff {
		rows = append(rows, []string{property, credential.Name, credential.Email, credential.Role,
			credential.Password, credential.ExpiresAt.UTC().Format("2006-01-02 15:04 UTC"), login})
	}
	switch f {
	case csvFormat:
		var out bytes.Buffer
		if err := reports.StreamSanitizedCSV(&out, header, rows); err != nil {
			return nil, err
		}
		return out.Bytes(), nil
	case xlsxFormat:
		return staffsheet.Write(append([][]string{header}, rows...))
	case pdfFormat:
		return renderCredentialPDF(property, login, rows)
	default:
		return []byte(credentialText(rows)), nil
	}
}

func renderCredentialPDF(property, login string, rows [][]string) ([]byte, error) {
	columns := []pdfdoc.Column{{Heading: "Email"}, {Heading: "Role"}, {Heading: "Temporary password"}, {Heading: "Expires"}}
	tables := make([]pdfdoc.Table, 0, len(rows))
	for _, row := range rows {
		tables = append(tables, pdfdoc.Table{Title: row[1], Columns: columns, Rows: [][]string{row[2:6]}})
	}
	return pdfdoc.Render(pdfdoc.Document{Title: "Roommah staff sign-in details", Subtitle: property,
		Header: []string{login}, Footer: "Set a new password after signing in.", Tables: tables})
}

func credentialText(rows [][]string) string {
	var out strings.Builder
	for i, row := range rows {
		if i != 0 {
			out.WriteString("\n\n")
		}
		fmt.Fprintf(&out, "%s · %s · %s\nSign in: %s\nEmail: %s\nTemporary password: %s\nExpires: %s\nSet a new password after signing in.",
			row[1], row[0], row[3], row[6], row[2], row[4], row[5])
	}
	return out.String()
}
