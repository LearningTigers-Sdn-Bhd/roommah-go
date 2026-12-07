package arrivalfile

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"app/integrations/staffsheet"
)

const (
	MaxBytes = 2 << 20
	MaxRows  = 300
)

var Headers = []string{"res_no", "guest", "room", "room_type", "arrival", "departure", "adults", "children", "total", "deposit", "company", "source", "status", "notes"}

var (
	titles     = regexp.MustCompile(`(?i)^(mr|ms|mrs|mdm|dr)\.\s*`)
	splitGroup = regexp.MustCompile(`-\d+$`)
)

type Row struct {
	Number                                               int
	Reference, Guest, Unit, UnitType, Arrival, Departure string
	Adults, Children, Total, Rate, Nights, Deposit       string
	Company, Source, Status, Notes                       string
}

func (r Row) GroupReference() string { return splitGroup.ReplaceAllString(r.Reference, "") }

func Read(name string, data []byte) ([]Row, error) {
	if len(data) == 0 || len(data) > MaxBytes {
		return nil, errors.New("Choose a CSV or XLSX file no larger than 2 MB.")
	}
	var cells [][]string
	var err error
	switch strings.ToLower(filepath.Ext(name)) {
	case ".csv":
		reader := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})))
		reader.FieldsPerRecord = -1
		cells, err = reader.ReadAll()
	case ".xlsx":
		cells, err = staffsheet.Read(data, MaxRows+1)
	default:
		return nil, errors.New("Choose a CSV or XLSX file.")
	}
	if err != nil || len(cells) < 2 || len(cells) > MaxRows+1 {
		return nil, errors.New("Read the arrival file as a table of 1 to 300 rows.")
	}
	return parseRows(cells)
}

func parseRows(cells [][]string) ([]Row, error) {
	headers := make(map[string]int, len(cells[0]))
	for index, name := range cells[0] {
		headers[strings.ToLower(strings.ReplaceAll(strings.TrimSpace(name), " ", ""))] = index
	}
	_, ezee := headers["res.no"]
	required := []string{"res_no", "guest", "arrival", "departure", "adults", "total"}
	if ezee {
		required = []string{"res.no", "guest", "arrival", "departure", "pax", "rate(rm)", "nights"}
	}
	for _, name := range required {
		if _, ok := headers[name]; !ok {
			return nil, fmt.Errorf("The arrival file is missing the %s column.", name)
		}
	}
	result := make([]Row, 0, len(cells)-1)
	for i, line := range cells[1:] {
		if strings.TrimSpace(strings.Join(line, "")) == "" {
			continue
		}
		get := func(key string) string {
			index, ok := headers[key]
			if !ok || index >= len(line) {
				return ""
			}
			return strings.TrimSpace(line[index])
		}
		row := Row{
			Number: i + 2, Reference: get("res_no"), Guest: titles.ReplaceAllString(get("guest"), ""),
			Unit: get("room"), UnitType: get("room_type"), Arrival: get("arrival"), Departure: get("departure"),
			Adults: get("adults"), Children: get("children"), Total: get("total"), Deposit: get("deposit"),
			Company: get("company"), Source: get("source"), Status: get("status"), Notes: get("notes"),
		}
		if ezee {
			readEzee(&row, get)
		}
		result = append(result, row)
	}
	return result, nil
}

func readEzee(row *Row, get func(string) string) {
	row.Reference, row.Status = get("res.no"), get("res.type")
	row.Rate, row.Nights, row.Deposit = get("rate(rm)"), get("nights"), get("deposit(rm)")
	row.Source, row.Notes = get("businesssource"), get("reservationremarks")
	row.Adults, row.Children, _ = strings.Cut(get("pax"), "/")
	room := get("room")
	if unit, roomType, found := strings.Cut(room, " - "); found {
		row.Unit, row.UnitType = strings.TrimSpace(unit), strings.TrimSpace(roomType)
	} else if strings.HasPrefix(room, "- ") {
		row.Unit, row.UnitType = "", strings.TrimSpace(strings.TrimPrefix(room, "- "))
	} else {
		row.Unit = room
	}
}

func GuestCount(raw string, fallback int) (int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fallback, nil
	}
	return strconv.Atoi(raw)
}
