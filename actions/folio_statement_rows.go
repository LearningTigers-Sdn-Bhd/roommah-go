package actions

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

func buildPostedRows(ctx context.Context, code string, stayID int64, folio models.Folio) ([]models.FolioLine, []FolioRow, numeric.Decimal, error) {
	lines, err := model.Query[models.FolioLine]().
		WhereEq("folio_id", folio.ID).
		OrderBy("service_date").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, nil, numeric.Decimal{}, err
	}

	payByLine, err := loadPaymentsByLine(ctx, folio.ID)
	if err != nil {
		return nil, nil, numeric.Decimal{}, err
	}

	reversedIDs := map[int64]bool{}
	childrenByParent := map[int64][]models.FolioLine{}
	total := numeric.MustParse("0.00")
	for _, l := range lines {
		total = total.Add(l.Amount)
		if l.ReversalOfID != nil {
			reversedIDs[*l.ReversalOfID] = true
		}
		if l.ParentLineID != nil {
			childrenByParent[*l.ParentLineID] = append(childrenByParent[*l.ParentLineID], l)
		}
	}

	rows := make([]FolioRow, 0, len(lines))
	for _, l := range lines {
		if l.ParentLineID != nil {
			continue
		}
		rows = append(rows, makePostedRow(code, stayID, folio.Status, l, 0, payByLine, reversedIDs))
		for _, child := range childrenByParent[l.ID] {
			rows = append(rows, makePostedRow(code, stayID, folio.Status, child, 1, payByLine, reversedIDs))
		}
	}

	return lines, rows, total.Round(2), nil
}

func loadPaymentsByLine(ctx context.Context, folioID int64) (map[int64]models.Payment, error) {
	payments, err := model.Query[models.Payment]().WhereEq("folio_id", folioID).Get(ctx)
	if err != nil {
		return nil, err
	}

	payByLine := make(map[int64]models.Payment, len(payments))
	for _, p := range payments {
		payByLine[p.FolioLineID] = p
	}

	return payByLine, nil
}

func makePostedRow(
	code string,
	stayID int64,
	folioStatus models.FolioStatus,
	l models.FolioLine,
	level int,
	payByLine map[int64]models.Payment,
	reversedIDs map[int64]bool,
) FolioRow {
	tags := rowTagsForLine(l, reversedIDs)
	payment, isPayment := payByLine[l.ID]
	desc, note := formatLineText(l, payment, isPayment)

	var postingDate *string
	if l.ServiceDate != l.PostingDate {
		p := l.PostingDate.String()
		postingDate = &p
	}

	canReverse := folioStatus == models.FolioOpen && level == 0 && l.ReversalOfID == nil && !isPayment && !reversedIDs[l.ID]
	var revURL *string
	if canReverse {
		u := fmt.Sprintf("/p/%s/stays/%d/folio-lines/%d/reversals", code, stayID, l.ID)
		revURL = &u
	}

	return FolioRow{
		ID:          fmt.Sprintf("line-%d", l.ID),
		LineID:      new(l.ID),
		State:       "posted",
		Level:       level,
		ServiceDate: l.ServiceDate.String(),
		PostingDate: postingDate,
		Description: desc,
		Note:        note,
		Amount:      l.Amount.Round(2).String(),
		Tags:        tags,
		CanReverse:  canReverse,
		ReverseURL:  revURL,
	}
}

func rowTagsForLine(l models.FolioLine, reversedIDs map[int64]bool) []models.Badge {
	tags := []models.Badge{}
	if reversedIDs[l.ID] {
		tags = append(tags, models.Badge{Value: "reversed", Label: "Reversed", Tone: models.ToneWarning})
	}
	if l.ReversalOfID != nil {
		tags = append(tags, models.Badge{Value: "reversal", Label: "Reversal", Tone: models.ToneWarning})
	}

	return tags
}

func formatLineText(l models.FolioLine, payment models.Payment, isPayment bool) (string, *string) {
	if !isPayment {
		return l.Description, nil
	}

	parts := []string{l.Description}
	if label := payment.Purpose.FolioRowLabel(); label != "" {
		parts = append(parts, label)
	}
	if payment.Reference != nil && *payment.Reference != "" {
		parts = append(parts, "Ref "+*payment.Reference)
	}

	noteParts := []string{payment.DocumentNumber()}
	if payment.ReceivedOn != l.PostingDate {
		noteParts = append(noteParts, "Received "+payment.ReceivedOn.String())
	}
	if payment.Notes != nil && *payment.Notes != "" {
		noteParts = append(noteParts, *payment.Notes)
	}
	joined := strings.Join(noteParts, " · ")

	return strings.Join(parts, " · "), &joined
}

func buildScheduledRows(nights []models.StayNight, taxes []models.Tax, postedKeys map[string]bool) ([]FolioRow, numeric.Decimal, int, *date.Date) {
	rows := []FolioRow{}
	schedTotal := numeric.MustParse("0.00")
	unposted := 0
	var nextDate *date.Date

	for _, n := range nights {
		if postedKeys[fmt.Sprintf("night:%d", n.ID)] {
			continue
		}
		unposted++
		if nextDate == nil {
			d := n.Date
			nextDate = &d
		}

		nightRows, gross := scheduledRowsForNight(n, taxes)
		rows = append(rows, nightRows...)
		schedTotal = schedTotal.Add(gross)
	}

	return rows, schedTotal.Round(2), unposted, nextDate
}

func scheduledRowsForNight(n models.StayNight, taxes []models.Tax) ([]FolioRow, numeric.Decimal) {
	taxRes, err := CalculateTaxes(n.Amount, 1, taxes)
	if err != nil {
		return nil, numeric.MustParse("0.00")
	}

	planName := "Nightly rate"
	if n.RatePlan != nil {
		planName = n.RatePlan.Name
	}

	rows := []FolioRow{{
		ID:          fmt.Sprintf("sched-night-%d", n.ID),
		State:       "scheduled",
		Level:       0,
		ServiceDate: n.Date.String(),
		Description: fmt.Sprintf("Nightly charge · %s", planName),
		Amount:      taxRes.Net.Round(2).String(),
		Tags:        []models.Badge{{Value: "scheduled", Label: "Scheduled", Tone: models.ToneNeutral}},
	}}
	for _, comp := range taxRes.Taxes {
		rows = append(rows, FolioRow{
			ID:          fmt.Sprintf("sched-night-%d-tax-%d", n.ID, comp.TaxID),
			State:       "scheduled",
			Level:       1,
			ServiceDate: n.Date.String(),
			Description: comp.Name,
			Amount:      comp.Amount.Round(2).String(),
			Tags:        []models.Badge{},
		})
	}

	return rows, taxRes.Gross
}
