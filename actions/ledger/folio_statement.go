package ledger

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

type FolioRow struct {
	ID               string         `json:"id"`
	LineID           *int64         `json:"lineId"`
	State            string         `json:"state"`
	Level            int            `json:"level"`
	ServiceDate      string         `json:"serviceDate"`
	PostingDate      *string        `json:"postingDate"`
	Description      string         `json:"description"`
	Note             *string        `json:"note"`
	Amount           string         `json:"amount"`
	Tags             []models.Badge `json:"tags"`
	CanReverse       bool           `json:"canReverse"`
	RemovesDiscount  bool           `json:"removesDiscount"`
	ReverseURL       *string        `json:"reverseUrl"`
	AddTaxURL        *string        `json:"addTaxUrl"`
	RemoveTaxURL     *string        `json:"removeTaxUrl"`
	PaymentID        *int64         `json:"paymentId"`
	PaymentMethod    string         `json:"paymentMethod"`
	RefundableAmount *string        `json:"refundableAmount"`
	CanRefund        bool           `json:"canRefund"`
	RefundURL        *string        `json:"refundUrl"`
	CanVoidPayment   bool           `json:"canVoidPayment"`
	VoidPaymentURL   *string        `json:"voidPaymentUrl"`
}

type FolioStatement struct {
	Status                   models.Badge `json:"status"`
	Number                   *string      `json:"number"`
	InvoiceNumber            *string      `json:"invoiceNumber"`
	Balance                  *string      `json:"balance"`
	ProjectedTotal           string       `json:"projectedTotal"`
	PendingOnlineRefundTotal *string      `json:"pendingOnlineRefundTotal"`
	LineCount                int          `json:"lineCount"`
	Currency                 string       `json:"currency"`
	IsOpen                   bool         `json:"isOpen"`
	IsClosed                 bool         `json:"isClosed"`
	CanClose                 bool         `json:"canClose"`
	CanReopen                bool         `json:"canReopen"`
	CanVoid                  bool         `json:"canVoid"`
	CanPrintInvoice          bool         `json:"canPrintInvoice"`
	UnpostedNights           int          `json:"unpostedNights"`
	NextNightDate            *string      `json:"nextNightDate"`
	CanPostNext              bool         `json:"canPostNext"`
	Rows                     []FolioRow   `json:"rows"`
}

type postedSummary struct {
	status           models.Badge
	number           *string
	balance          *string
	total            numeric.Decimal
	count            int
	hasPayments      bool
	pendingRefundTot numeric.Decimal
	rows             []FolioRow
	keys             map[string]bool
}

func BuildFolioStatement(ctx context.Context, prop *models.Property, stay *models.Stay) (FolioStatement, error) {
	folio, hasFolio, err := loadActiveFolio(ctx, prop.ID, stay.ID)
	if err != nil {
		return FolioStatement{}, err
	}

	nights, taxes, err := loadStayNightsAndTaxes(ctx, prop, *stay)
	if err != nil {
		return FolioStatement{}, err
	}

	posted, err := summarizePostedFolio(ctx, prop, stay.ID, folio, hasFolio)
	if err != nil {
		return FolioStatement{}, err
	}

	floorDate, err := propertyServiceDateFloorTx(ctx, prop)
	if err != nil {
		return FolioStatement{}, err
	}
	schedRows, schedTotal, unpostedNights, nextNight := buildScheduledRows(ctx, prop, *stay, nights, taxes, posted.keys, floorDate)
	dayUseRows, dayUseTotal, err := scheduledDayUse(ctx, prop, *stay, posted.keys)
	if err != nil {
		return FolioStatement{}, err
	}
	schedRows = append(schedRows, dayUseRows...)
	schedTotal = schedTotal.Add(dayUseTotal)
	if hasFolio {
		facRows, facTotal, err := scheduledFacilityRows(ctx, prop, folio, posted.keys)
		if err != nil {
			return FolioStatement{}, err
		}
		schedRows = append(schedRows, facRows...)
		schedTotal = schedTotal.Add(facTotal)
	}
	nextNightStr, canPostNext := nextNightAction(prop.BusinessDate, stay.Status, folio.Status, hasFolio, nextNight)

	var pendingStr *string
	if posted.pendingRefundTot.Sign() > 0 {
		s := posted.pendingRefundTot.Round(2).String()
		pendingStr = &s
	}

	return FolioStatement{
		Status:                   posted.status,
		Number:                   posted.number,
		InvoiceNumber:            folio.InvoiceNumber,
		Balance:                  posted.balance,
		ProjectedTotal:           posted.total.Add(schedTotal).Round(2).String(),
		PendingOnlineRefundTotal: pendingStr,
		LineCount:                posted.count,
		Currency:                 prop.Currency,
		IsOpen:                   !hasFolio || folio.Status == models.FolioOpen,
		IsClosed:                 hasFolio && folio.Status == models.FolioClosed,
		CanClose:                 hasFolio && folio.Status == models.FolioOpen && posted.total.IsZero() && posted.pendingRefundTot.IsZero(),
		CanReopen:                hasFolio && folio.Status == models.FolioClosed,
		CanVoid:                  hasFolio && folio.Status == models.FolioOpen && posted.total.IsZero() && !posted.hasPayments,
		CanPrintInvoice:          hasFolio && folio.Status == models.FolioClosed && folio.InvoiceNumber != nil,
		UnpostedNights:           unpostedNights,
		NextNightDate:            nextNightStr,
		CanPostNext:              canPostNext,
		Rows:                     append(posted.rows, schedRows...),
	}, nil
}

func loadActiveFolio(ctx context.Context, propertyID, stayID int64) (models.Folio, bool, error) {
	folio, err := model.Query[models.Folio]().
		WhereEq("property_id", propertyID).
		WhereEq("stay_id", stayID).
		Where("status", "<>", models.FolioVoided).
		First(ctx)
	if db.IsNotFound(err) {
		return models.Folio{}, false, nil
	}

	return folio, err == nil, err
}

func loadStayNightsAndTaxes(ctx context.Context, prop *models.Property, stay models.Stay) ([]models.StayNight, []models.Tax, error) {
	nights, err := model.Query[models.StayNight]().
		WhereEq("stay_id", stay.ID).
		With("rate_plan").
		OrderBy("date").
		Get(ctx)
	if err != nil {
		return nil, nil, err
	}

	taxes, err := TaxesForStay(ctx, prop, stay)
	return nights, taxes, err
}

func summarizePostedFolio(ctx context.Context, prop *models.Property, stayID int64, folio models.Folio, hasFolio bool) (postedSummary, error) {
	summary := postedSummary{
		status:           models.Badge{Value: "not_started", Label: "Not started", Tone: models.ToneNeutral},
		total:            numeric.MustParse("0.00"),
		pendingRefundTot: numeric.MustParse("0.00"),
		rows:             []FolioRow{},
		keys:             map[string]bool{},
	}
	if !hasFolio {
		return summary, nil
	}

	lines, rows, total, hasPay, pendingTot, err := buildPostedRows(ctx, prop, stayID, folio)
	if err != nil {
		return postedSummary{}, err
	}

	balStr := total.Round(2).String()
	summary.status = folio.Status.Badge()
	summary.number = new(folio.Number)
	summary.balance = &balStr
	summary.total = total
	summary.count = len(lines)
	summary.hasPayments = hasPay
	summary.pendingRefundTot = pendingTot
	summary.rows = rows
	for _, l := range lines {
		summary.keys[l.IdempotencyKey] = true
	}

	return summary, nil
}

func nextNightAction(businessDate date.Date, stayStatus models.StayStatus, folioStatus models.FolioStatus, hasFolio bool, nextNight *date.Date) (*string, bool) {
	if nextNight == nil || stayStatus == models.StayCancelled || (hasFolio && folioStatus != models.FolioOpen) {
		return nil, false
	}

	s := nextNight.String()
	return &s, !nextNight.After(businessDate)
}
