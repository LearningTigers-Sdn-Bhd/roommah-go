package ledger

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/access"
	"app/models"
)

type paymentRowState struct {
	byLine           map[int64]models.Payment
	refundedByOrig   map[int64]numeric.Decimal
	pendingByOrig    map[int64]numeric.Decimal
	pendingTotal     numeric.Decimal
	hasAnyPaymentRow bool
}

func buildPostedRows(ctx context.Context, prop *models.Property, stayID int64, folio models.Folio) ([]models.FolioLine, []FolioRow, numeric.Decimal, bool, numeric.Decimal, error) {
	lines, err := model.Query[models.FolioLine]().
		WhereEq("folio_id", folio.ID).
		OrderBy("service_date").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, nil, numeric.Decimal{}, false, numeric.Decimal{}, err
	}

	payState, err := loadPaymentRowState(ctx, folio.ID)
	if err != nil {
		return nil, nil, numeric.Decimal{}, false, numeric.Decimal{}, err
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
		var appendTree func(line models.FolioLine, level int)
		appendTree = func(line models.FolioLine, level int) {
			rows = append(rows, makePostedRow(prop, stayID, folio.Status, line, level, payState, reversedIDs))
			for _, child := range childrenByParent[line.ID] {
				appendTree(child, level+1)
			}
		}
		appendTree(l, 0)
	}

	return lines, rows, total.Round(2), payState.hasAnyPaymentRow, payState.pendingTotal.Round(2), nil
}

func loadPaymentRowState(ctx context.Context, folioID int64) (paymentRowState, error) {
	payments, err := model.Query[models.Payment]().WhereEq("folio_id", folioID).Get(ctx)
	if err != nil {
		return paymentRowState{}, err
	}
	gwRefunds, err := db.Select[RefundAllocation](ctx, `
		select r.payment_id, r.amount from gateway_refund_allocations r
		join payments p on p.id = r.payment_id and p.property_id = r.property_id
		where p.folio_id = ? and r.status = 'pending'
	`, folioID)
	if err != nil {
		return paymentRowState{}, err
	}

	state := paymentRowState{
		byLine:           make(map[int64]models.Payment, len(payments)),
		refundedByOrig:   map[int64]numeric.Decimal{},
		pendingByOrig:    map[int64]numeric.Decimal{},
		pendingTotal:     numeric.MustParse("0.00"),
		hasAnyPaymentRow: len(payments) > 0,
	}
	for _, p := range payments {
		state.byLine[p.FolioLineID] = p
		if p.RefundOfID != nil {
			prev := state.refundedByOrig[*p.RefundOfID]
			if prev.Equal(numeric.Decimal{}) {
				prev = numeric.MustParse("0.00")
			}
			state.refundedByOrig[*p.RefundOfID] = prev.Add(p.Amount)
		}
	}
	for _, gr := range gwRefunds {
		prev := state.pendingByOrig[gr.PaymentID]
		if prev.Equal(numeric.Decimal{}) {
			prev = numeric.MustParse("0.00")
		}
		state.pendingByOrig[gr.PaymentID] = prev.Add(gr.Amount)
		state.pendingTotal = state.pendingTotal.Add(gr.Amount)
	}
	return state, nil
}

func makePostedRow(
	prop *models.Property,
	stayID int64,
	folioStatus models.FolioStatus,
	l models.FolioLine,
	level int,
	payState paymentRowState,
	reversedIDs map[int64]bool,
) FolioRow {
	payment, isPayment := payState.byLine[l.ID]
	tags := rowTagsForLine(l, payment, isPayment, reversedIDs)
	desc, note := formatLineText(l, payment, isPayment)

	var postingDate *string
	if l.ServiceDate != l.PostingDate {
		p := l.PostingDate.String()
		postingDate = &p
	}

	live := folioStatus == models.FolioOpen && l.ReversalOfID == nil && !isPayment && !reversedIDs[l.ID]
	isDiscount := l.Kind == models.TransactionAdjustment && level == 1
	canReverse := live && (level == 0 || isDiscount)
	var revURL *string
	if canReverse {
		u := fmt.Sprintf("/p/%s/stays/%d/folio-lines/%d/reversals", prop.Code, stayID, l.ID)
		if isDiscount {
			u = fmt.Sprintf("/p/%s/stays/%d/folio-lines/%d/discount-removals", prop.Code, stayID, l.ID)
		}
		revURL = &u
	}

	row := FolioRow{
		ID:              fmt.Sprintf("line-%d", l.ID),
		LineID:          new(l.ID),
		State:           "posted",
		Level:           level,
		ServiceDate:     l.ServiceDate.String(),
		PostingDate:     postingDate,
		Description:     desc,
		Note:            note,
		Amount:          l.Amount.Round(2).String(),
		Tags:            tags,
		CanReverse:      canReverse,
		ReverseURL:      revURL,
		RemovesDiscount: isDiscount,
	}
	attachTaxActions(&row, prop, stayID, l, live, level)
	if isPayment && payment.RefundOfID == nil {
		attachPaymentActions(&row, prop, stayID, folioStatus, l, payment, payState)
	}
	return row
}

func attachPaymentActions(
	row *FolioRow,
	prop *models.Property,
	stayID int64,
	folioStatus models.FolioStatus,
	l models.FolioLine,
	p models.Payment,
	payState paymentRowState,
) {
	row.PaymentID = new(p.ID)
	row.PaymentMethod = string(p.Method)
	if folioStatus != models.FolioOpen {
		return
	}

	refunded := payState.refundedByOrig[p.ID]
	pending := payState.pendingByOrig[p.ID]
	remaining := p.Amount.Sub(refunded).Sub(pending).Round(2)
	if remaining.Sign() > 0 {
		s := remaining.String()
		u := fmt.Sprintf("/p/%s/stays/%d/payments/%d/refunds", prop.Code, stayID, p.ID)
		row.RefundableAmount = &s
		row.CanRefund = true
		row.RefundURL = &u
	}
	if p.Method != models.PaymentOnline && l.PostingDate == prop.BusinessDate && refunded.Sign() == 0 && pending.Sign() == 0 {
		u := fmt.Sprintf("/p/%s/stays/%d/payments/%d/voids", prop.Code, stayID, p.ID)
		row.CanVoidPayment = true
		row.VoidPaymentURL = &u
	}
}

func rowTagsForLine(l models.FolioLine, payment models.Payment, isPayment bool, reversedIDs map[int64]bool) []models.Badge {
	tags := []models.Badge{}
	if reversedIDs[l.ID] {
		tags = append(tags, models.Badge{Value: "reversed", Label: "Reversed", Tone: models.ToneWarning})
	}
	if l.ReversalOfID != nil {
		tags = append(tags, models.Badge{Value: "reversal", Label: "Reversal", Tone: models.ToneWarning})
	}
	if isPayment && payment.RefundOfID != nil {
		label := "Refund"
		if payment.Voided {
			label = "Voided"
		}
		tags = append(tags, models.Badge{Value: "refund", Label: label, Tone: models.ToneInfo})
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

func buildScheduledRows(ctx context.Context, prop *models.Property, stay models.Stay, nights []models.StayNight, taxes []models.Tax, postedKeys map[string]bool, floorDate *date.Date) ([]FolioRow, numeric.Decimal, int, *date.Date) {
	rows := []FolioRow{}
	schedTotal := numeric.MustParse("0.00")
	unposted := 0
	var nextDate *date.Date

	for i, n := range nights {
		if postedKeys[fmt.Sprintf("night:%d", n.ID)] || (floorDate != nil && n.Date.Before(*floorDate)) {
			continue
		}
		unposted++
		if nextDate == nil {
			d := n.Date
			nextDate = &d
		}

		nightRows, gross := scheduledNightRowsWithInclusions(ctx, prop, stay, n, i == 0, taxes)
		rows = append(rows, nightRows...)
		schedTotal = schedTotal.Add(gross)
	}

	return rows, schedTotal.Round(2), unposted, nextDate
}

func scheduledRowsForNight(n models.StayNight, taxes []models.Tax) ([]FolioRow, numeric.Decimal) {
	taxRes, err := access.CalculateTaxes(n.Amount, 1, taxes)
	if err != nil {
		return nil, numeric.MustParse("0.00")
	}

	planName := "Nightly rate"
	if n.RatePlan != nil {
		planName = n.RatePlan.Name
	}

	return scheduledChargeRows(fmt.Sprintf("sched-night-%d", n.ID), n.Date, "Nightly charge · "+planName, taxRes), taxRes.Gross
}

func scheduledChargeRows(key string, day date.Date, description string, taxRes access.TaxResult) []FolioRow {
	rows := []FolioRow{{
		ID:          key,
		State:       "scheduled",
		Level:       0,
		ServiceDate: day.String(),
		Description: description,
		Amount:      taxRes.Net.Round(2).String(),
		Tags:        []models.Badge{{Value: "scheduled", Label: "Scheduled", Tone: models.ToneNeutral}},
	}}
	for _, comp := range taxRes.Taxes {
		rows = append(rows, FolioRow{
			ID:          fmt.Sprintf("%s-tax-%d", key, comp.TaxID),
			State:       "scheduled",
			Level:       1,
			ServiceDate: day.String(),
			Description: comp.Name,
			Amount:      comp.Amount.Round(2).String(),
			Tags:        []models.Badge{},
		})
	}

	return rows
}

// attachTaxActions offers Add tax on a live charge and Remove tax on its live tax lines.
func attachTaxActions(row *FolioRow, prop *models.Property, stayID int64, l models.FolioLine, live bool, level int) {
	switch {
	case live && level == 0 && l.Kind == models.TransactionCharge:
		row.AddTaxURL = new(fmt.Sprintf("/p/%s/stays/%d/folio-lines/%d/taxes", prop.Code, stayID, l.ID))
	case live && level == 1 && l.Kind == models.TransactionTax && l.ParentLineID != nil:
		row.RemoveTaxURL = new(fmt.Sprintf("/p/%s/stays/%d/folio-lines/%d/taxes/%d", prop.Code, stayID, *l.ParentLineID, l.ID))
	}
}
