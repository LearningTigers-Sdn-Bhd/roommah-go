package staffsheet

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path"
	"strconv"
	"strings"
)

const partLimit = 8 << 20

type cell struct {
	Ref    string   `xml:"r,attr"`
	Type   string   `xml:"t,attr"`
	Value  string   `xml:"v"`
	Inline xlsxText `xml:"is"`
}

type xlsxText struct {
	Text string `xml:"t"`
	Runs []struct {
		Text string `xml:"t"`
	} `xml:"r"`
}

func (v xlsxText) string() string {
	var text strings.Builder
	text.WriteString(v.Text)
	for _, run := range v.Runs {
		text.WriteString(run.Text)
	}
	return text.String()
}

func Read(raw []byte, maxRows int) ([][]string, error) {
	ar, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, err
	}
	files := make(map[string]*zip.File, len(ar.File))
	for _, file := range ar.File {
		files[file.Name] = file
	}
	first, err := sheetPath(files)
	if err != nil {
		return nil, err
	}
	var shared struct {
		Text []xlsxText `xml:"si"`
	}
	if file := files["xl/sharedStrings.xml"]; file != nil {
		if err := decodePart(file, &shared); err != nil {
			return nil, err
		}
	}
	file, err := openPart(files[first])
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return readSheet(xml.NewDecoder(io.LimitReader(file, partLimit+1)), shared.Text, maxRows)
}

func sheetPath(files map[string]*zip.File) (string, error) {
	var workbook struct {
		Sheets []struct {
			ID string `xml:"id,attr"`
		} `xml:"sheets>sheet"`
	}
	if err := decodePart(files["xl/workbook.xml"], &workbook); err != nil {
		return "", err
	}
	if len(workbook.Sheets) == 0 {
		return "", errors.New("the workbook has no sheets")
	}
	var relationships struct {
		Rows []struct {
			ID     string `xml:"Id,attr"`
			Target string `xml:"Target,attr"`
			Mode   string `xml:"TargetMode,attr"`
		} `xml:"Relationship"`
	}
	if err := decodePart(files["xl/_rels/workbook.xml.rels"], &relationships); err != nil {
		return "", err
	}
	for _, rel := range relationships.Rows {
		if rel.ID == workbook.Sheets[0].ID && rel.Mode != "External" {
			if strings.HasPrefix(rel.Target, "/") {
				return path.Clean(strings.TrimPrefix(rel.Target, "/")), nil
			}
			return path.Join("xl", rel.Target), nil
		}
	}
	return "", errors.New("the first sheet is missing")
}

func readSheet(decoder *xml.Decoder, shared []xlsxText, maxRows int) ([][]string, error) {
	rows := make([][]string, 0)
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			return rows, nil
		}
		if err != nil {
			return nil, err
		}
		start, ok := token.(xml.StartElement)
		if !ok || start.Name.Local != "row" {
			continue
		}
		var row struct {
			Cells []cell `xml:"c"`
		}
		if err := decoder.DecodeElement(&row, &start); err != nil {
			return nil, err
		}
		values, err := rowValues(row.Cells, shared)
		if err != nil {
			return nil, err
		}
		if len(values) == 0 {
			continue
		}
		if len(rows) >= maxRows {
			return nil, fmt.Errorf("the file has more than %d rows", maxRows-1)
		}
		rows = append(rows, values)
	}
}

func rowValues(cells []cell, shared []xlsxText) ([]string, error) {
	var values []string
	for _, c := range cells {
		value, err := cellValue(c, shared)
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(value) == "" {
			continue
		}
		column := columnNumber(c.Ref)
		if column < 1 || column > 16 {
			return nil, errors.New("the file has unexpected columns")
		}
		if column > len(values) {
			values = append(values, make([]string, column-len(values))...)
		}
		values[column-1] = value
	}
	return values, nil
}

func columnNumber(ref string) int {
	number := 0
	for _, char := range ref {
		if char < 'A' || char > 'Z' || number > 16 {
			break
		}
		number = 26*number + int(char-'A'+1)
	}
	return number
}

func cellValue(c cell, shared []xlsxText) (string, error) {
	switch c.Type {
	case "inlineStr":
		return c.Inline.string(), nil
	case "s":
		i, err := strconv.Atoi(c.Value)
		if err != nil || i < 0 || i >= len(shared) {
			return "", errors.New("invalid shared text in workbook")
		}
		return shared[i].string(), nil
	default:
		return c.Value, nil
	}
}

func decodePart(file *zip.File, dst any) error {
	r, err := openPart(file)
	if err != nil {
		return err
	}
	defer r.Close()
	return xml.NewDecoder(io.LimitReader(r, partLimit+1)).Decode(dst)
}

func openPart(file *zip.File) (io.ReadCloser, error) {
	if file == nil || file.UncompressedSize64 > partLimit {
		return nil, errors.New("worksheet files are missing or too large")
	}
	return file.Open()
}
