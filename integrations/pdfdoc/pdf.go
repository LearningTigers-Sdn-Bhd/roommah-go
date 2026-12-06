package pdfdoc

import (
	_ "embed"
	"strings"

	"github.com/signintech/gopdf"
)

//go:embed Geist-Regular.ttf
var regular []byte

//go:embed Geist-Bold.ttf
var bold []byte

type Column struct {
	Heading string
	Numeric bool
}

type Table struct {
	Title   string
	Columns []Column
	Rows    [][]string
	Totals  []string
	Note    string
}

type Document struct {
	Title     string
	Subtitle  string
	Header    []string
	Footer    string
	Landscape bool
	Tables    []Table
	Signature []byte
}

type renderer struct {
	pdf  gopdf.GoPdf
	page gopdf.Rect
	y    float64
}

const margin = 35.0

func Render(doc Document) ([]byte, error) {
	page := *gopdf.PageSizeA4
	if doc.Landscape {
		page.W, page.H = page.H, page.W
	}
	r := renderer{page: page}
	r.pdf.Start(gopdf.Config{PageSize: page})
	if err := r.pdf.AddTTFFontData("Geist", regular); err != nil {
		return nil, err
	}
	if err := r.pdf.AddTTFFontData("Geist Bold", bold); err != nil {
		return nil, err
	}
	r.newPage()
	if err := r.text(doc.Title, "Geist Bold", 19); err != nil {
		return nil, err
	}
	if err := r.text(doc.Subtitle, "Geist", 10); err != nil {
		return nil, err
	}
	for _, line := range doc.Header {
		if err := r.text(line, "Geist", 9); err != nil {
			return nil, err
		}
	}
	for _, table := range doc.Tables {
		if err := r.renderTable(table); err != nil {
			return nil, err
		}
	}
	if len(doc.Signature) > 0 {
		if err := r.signature(doc.Signature); err != nil {
			return nil, err
		}
	}
	if err := r.text(doc.Footer, "Geist", 9); err != nil {
		return nil, err
	}
	return r.pdf.GetBytesPdfReturnErr()
}

func (r *renderer) newPage() {
	r.pdf.AddPage()
	r.y = margin
	r.pdf.SetStrokeColor(200, 200, 205)
	r.pdf.SetLineWidth(0.45)
}

func (r *renderer) text(value, font string, size int) error {
	if value == "" {
		return nil
	}
	if err := r.pdf.SetFont(font, "", size); err != nil {
		return err
	}
	lines, err := r.pdf.SplitTextWithWordWrap(value, r.page.W-margin*2)
	if err != nil {
		return err
	}
	for _, line := range lines {
		h := float64(size + 4)
		if r.y+h > r.page.H-margin {
			r.newPage()
		}
		r.pdf.SetXY(margin, r.y)
		if err := r.pdf.Cell(&gopdf.Rect{W: r.page.W - margin*2, H: h}, line); err != nil {
			return err
		}
		r.y += h
	}
	return nil
}

func (r *renderer) renderTable(t Table) error {
	if len(t.Columns) == 0 {
		return r.text(t.Note, "Geist", 9)
	}
	r.y += 12
	if r.y+60 > r.page.H-margin {
		r.newPage()
	}
	if err := r.text(t.Title, "Geist Bold", 12); err != nil {
		return err
	}
	size := 9
	if len(t.Columns) > 9 {
		size = 8
	}
	headings := make([]string, len(t.Columns))
	widths := make([]float64, len(t.Columns))
	weight := 0.0
	for i, c := range t.Columns {
		headings[i] = c.Heading
		widths[i] = 1.2
		if c.Numeric {
			widths[i] = 1
			if label, currency, ok := strings.Cut(c.Heading, " ("); ok {
				headings[i] = label + "\n(" + currency
			}
		}
		switch c.Heading {
		case "Description", "Notes", "Value", "Reason":
			widths[i] = 2
		case "Unit", "Code", "Qty":
			widths[i] = 0.8
		}
		weight += widths[i]
	}
	for i := range widths {
		widths[i] *= (r.page.W - margin*2) / weight
	}
	header := func() error { return r.renderRow(t.Columns, widths, headings, "Geist Bold", size, nil) }
	if err := header(); err != nil {
		return err
	}
	for _, row := range t.Rows {
		if err := r.renderRow(t.Columns, widths, row, "Geist", size, header); err != nil {
			return err
		}
	}
	if t.Totals != nil {
		if err := r.renderRow(t.Columns, widths, t.Totals, "Geist Bold", size, header); err != nil {
			return err
		}
	}
	return r.text(t.Note, "Geist", 9)
}

func (r *renderer) renderRow(columns []Column, widths []float64, row []string, font string, size int, header func() error) error {
	const padding = 3.0
	cellText := make([][]string, len(columns))
	if err := r.pdf.SetFont(font, "", size); err != nil {
		return err
	}
	height := float64(size + 4)
	lines := 1
	for i := range columns {
		if i >= len(row) || strings.TrimSpace(row[i]) == "" {
			continue
		}
		wrapped, err := r.pdf.SplitTextWithWordWrap(row[i], widths[i]-padding*2)
		if err != nil {
			return err
		}
		cellText[i] = wrapped
		lines = max(lines, len(wrapped))
	}
	if header != nil && r.y+min(float64(lines)*height, r.page.H-margin*2-65)+padding > r.page.H-margin {
		if err := r.continueTable(header, font, size); err != nil {
			return err
		}
	}
	for l := 0; l < lines; l++ {
		if r.y+height+padding > r.page.H-margin && header != nil {
			if err := r.continueTable(header, font, size); err != nil {
				return err
			}
		}
		x := margin
		for i, col := range columns {
			if l < len(cellText[i]) {
				if err := r.drawCell(x+padding, widths[i]-padding*2, height, cellText[i][l], col.Numeric); err != nil {
					return err
				}
			}
			x += widths[i]
		}
		r.y += height
	}
	r.pdf.Line(margin, r.y, r.page.W-margin, r.y)
	r.y += padding
	return nil
}

func (r *renderer) continueTable(header func() error, font string, size int) error {
	r.newPage()
	if err := header(); err != nil {
		return err
	}
	return r.pdf.SetFont(font, "", size)
}

func (r *renderer) drawCell(x, width, height float64, value string, number bool) error {
	r.pdf.SetXY(x, r.y)
	align := gopdf.Left
	if number {
		align = gopdf.Right
	}
	return r.pdf.CellWithOption(&gopdf.Rect{W: width, H: height}, value, gopdf.CellOption{Align: align | gopdf.Middle})
}

func (r *renderer) signature(data []byte) error {
	if r.y+124 > r.page.H-margin {
		r.newPage()
	}
	r.y += 10
	if err := r.text("Signature", "Geist Bold", 11); err != nil {
		return err
	}
	holder, err := gopdf.ImageHolderByBytes(data)
	if err != nil {
		return err
	}
	return r.pdf.ImageByHolder(holder, margin, r.y, &gopdf.Rect{W: 222, H: 86})
}
