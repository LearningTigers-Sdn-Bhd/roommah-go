package staffimports

import (
	"encoding/csv"
	"errors"
	"io"
	"path"
	"strings"

	"go.laravel.com/web"

	"app/actions/access"
	"app/guards"
	"app/integrations/staffsheet"
)

const maxFileBytes = 1 << 20

type importForm struct {
	File *web.Upload `json:"file"`
}

type previewRow struct {
	Name    string  `json:"name"`
	Email   string  `json:"email"`
	RoleID  *int64  `json:"role_id"`
	Problem *string `json:"problem"`
}

func Store(r *web.Request) *web.Response {
	form, err := r.Bind[importForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.File == nil || form.File.Size > maxFileBytes {
		return web.Invalid("file", "Choose a CSV or XLSX file up to 1 MB.")
	}
	rows, err := readUpload(form.File)
	if err != nil {
		return web.Invalid("file", err.Error())
	}
	prop := guards.CurrentProperty(r)
	current := guards.CurrentRole(r)
	roles, err := access.GrantableStaffRoles(r, prop.ID, current != nil && current.IsOwner())
	if err != nil {
		return web.Fail(err)
	}
	byName := make(map[string]int64, len(roles))
	for _, role := range roles {
		byName[strings.ToLower(role.Name)] = role.ID
	}
	preview, err := buildPreview(rows, byName)
	if err != nil {
		return web.Invalid("file", err.Error())
	}
	return web.JSON(map[string]any{"rows": preview}).WithHeader("Cache-Control", "private, no-store")
}

func readUpload(upload *web.Upload) ([][]string, error) {
	file, err := upload.Open()
	if err != nil {
		return nil, errors.New("the file could not be opened")
	}
	defer file.Close()
	switch strings.ToLower(path.Ext(upload.Name)) {
	case ".csv":
		return readCSV(io.LimitReader(file, maxFileBytes+1))
	case ".xlsx":
		raw, err := io.ReadAll(io.LimitReader(file, maxFileBytes+1))
		if err != nil || len(raw) > maxFileBytes {
			return nil, errors.New("the workbook could not be read")
		}
		rows, err := staffsheet.Read(raw, access.MaxStaffBulkRows+1)
		if err != nil {
			return nil, errors.New("use an XLSX workbook with up to 200 rows on the first sheet")
		}
		return rows, nil
	default:
		return nil, errors.New("choose a CSV or XLSX file")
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
			return nil, errors.New("check the CSV's commas and quotes")
		}
		if strings.TrimSpace(strings.Join(row, "")) == "" {
			continue
		}
		if len(rows) >= access.MaxStaffBulkRows+1 {
			return nil, errors.New("the file has more than 200 rows")
		}
		rows = append(rows, row)
	}
}

func buildPreview(rows [][]string, roles map[string]int64) ([]previewRow, error) {
	if len(rows) == 0 || len(rows[0]) != 3 {
		return nil, errors.New("the first row must have the columns name, email and role")
	}
	columns := make(map[string]int, 3)
	for i, key := range rows[0] {
		columns[strings.ToLower(strings.TrimSpace(strings.TrimPrefix(key, "\ufeff")))] = i
	}
	if len(columns) != 3 || !hasStaffHeaders(columns) {
		return nil, errors.New("the first row must have the columns name, email and role")
	}
	result := make([]previewRow, 0, len(rows)-1)
	for _, fields := range rows[1:] {
		if len(fields) > 3 {
			return nil, errors.New("each row should have up to three columns")
		}
		var values [3]string
		copy(values[:], fields)
		role := strings.TrimSpace(values[columns["role"]])
		row := previewRow{Name: strings.TrimSpace(values[columns["name"]]), Email: strings.ToLower(strings.TrimSpace(values[columns["email"]]))}
		if id, ok := roles[strings.ToLower(role)]; ok {
			row.RoleID = &id
		} else if role == "" {
			row.Problem = new("Choose a role.")
		} else {
			row.Problem = new("Choose a role available at this property.")
		}
		result = append(result, row)
	}
	return result, nil
}

func hasStaffHeaders(fields map[string]int) bool {
	for _, header := range []string{"name", "email", "role"} {
		if _, ok := fields[header]; !ok {
			return false
		}
	}
	return true
}
