package ledger

import (
	"context"
	"errors"

	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

var ErrInvoiceNotAvailable = errors.New("invoice is only available for a closed folio")

type InvoiceLine struct {
	ServiceDate string `json:"serviceDate"`
	Description string `json:"description"`
	Quantity    int    `json:"quantity"`
	UnitAmount  string `json:"unitAmount"`
	Amount      string `json:"amount"`
}

type InvoiceTaxRow struct {
	Name   string `json:"name"`
	Amount string `json:"amount"`
}

type InvoicePaymentRow struct {
	Date        string `json:"date"`
	DocumentNo  string `json:"documentNo"`
	Method      string `json:"method"`
	Description string `json:"description"`
	Amount      string `json:"amount"`
}

type FolioInvoice struct {
	Letterhead    core.PropertyLetterhead `json:"letterhead"`
	InvoiceNumber string                  `json:"invoiceNumber"`
	FolioNumber   string                  `json:"folioNumber"`
	ClosedDate    string                  `json:"closedDate"`
	PropertyName  string                  `json:"propertyName"`
	Currency      string                  `json:"currency"`
	StayRef       string                  `json:"stayRef"`
	GuestName     string                  `json:"guestName"`
	UnitName      string                  `json:"unitName"`
	ArrivalDate   string                  `json:"arrivalDate"`
	DepartureDate string                  `json:"departureDate"`
	Charges       []InvoiceLine           `json:"charges"`
	Taxes         []InvoiceTaxRow         `json:"taxes"`
	Payments      []InvoicePaymentRow     `json:"payments"`
	Subtotal      string                  `json:"subtotal"`
	TaxTotal      string                  `json:"taxTotal"`
	Total         string                  `json:"total"`
	PaidTotal     string                  `json:"paidTotal"`
	Balance       string                  `json:"balance"`
}

func BuildFolioInvoice(ctx context.Context, prop *models.Property, stayID int64) (FolioInvoice, error) {
	stay, err := model.Query[models.Stay]().
		WhereEq("id", stayID).
		WhereEq("property_id", prop.ID).
		With("guest", "unit").
		First(ctx)
	if err != nil {
		return FolioInvoice{}, err
	}

	folio, hasFolio, err := loadActiveFolio(ctx, prop.ID, stay.ID)
	if err != nil {
		return FolioInvoice{}, err
	}
	if !hasFolio || folio.Status != models.FolioClosed || folio.InvoiceNumber == nil {
		return FolioInvoice{}, ErrInvoiceNotAvailable
	}

	lines, err := model.Query[models.FolioLine]().WhereEq("folio_id", folio.ID).OrderBy("service_date").OrderBy("id").Get(ctx)
	if err != nil {
		return FolioInvoice{}, err
	}
	payments, err := model.Query[models.Payment]().WhereEq("folio_id", folio.ID).Get(ctx)
	if err != nil {
		return FolioInvoice{}, err
	}

	header, err := core.PropertyPrintHeader(ctx, prop)
	if err != nil {
		return FolioInvoice{}, err
	}
	invoice := assembleInvoiceDocument(prop, stay, folio, lines, payments)
	invoice.Letterhead = header
	return invoice, nil
}

func assembleInvoiceDocument(
	prop *models.Property,
	stay models.Stay,
	folio models.Folio,
	lines []models.FolioLine,
	payments []models.Payment,
) FolioInvoice {
	reversed := map[int64]bool{}
	for _, l := range lines {
		if l.ReversalOfID != nil {
			reversed[*l.ReversalOfID] = true
		}
	}
	payByLine := map[int64]models.Payment{}
	for _, p := range payments {
		payByLine[p.FolioLineID] = p
	}

	charges, taxRows, payRows, sub, taxTot, paidTot := collectInvoiceSections(lines, reversed, payByLine)
	total := sub.Add(taxTot).Round(2)
	balance := total.Add(paidTot).Round(2)

	closedDate := prop.BusinessDate.String()
	if folio.ClosedAt != nil {
		closedDate = folio.ClosedAt.Format("2006-01-02")
	}
	guestName, unitName := "", ""
	if stay.Guest != nil {
		guestName = stay.Guest.Name
	}
	if stay.Unit != nil {
		unitName = stay.Unit.Name
	}

	return FolioInvoice{
		InvoiceNumber: *folio.InvoiceNumber, FolioNumber: folio.Number, ClosedDate: closedDate,
		PropertyName: prop.Name, Currency: prop.Currency, StayRef: stay.Reference,
		GuestName: guestName, UnitName: unitName,
		ArrivalDate: stay.ArrivalDate.String(), DepartureDate: stay.DepartureDate.String(),
		Charges: charges, Taxes: taxRows, Payments: payRows,
		Subtotal: sub.Round(2).String(), TaxTotal: taxTot.Round(2).String(),
		Total: total.String(), PaidTotal: paidTot.Neg().Round(2).String(), Balance: balance.String(),
	}
}

func collectInvoiceSections(
	lines []models.FolioLine,
	reversed map[int64]bool,
	payByLine map[int64]models.Payment,
) ([]InvoiceLine, []InvoiceTaxRow, []InvoicePaymentRow, numeric.Decimal, numeric.Decimal, numeric.Decimal) {
	charges := []InvoiceLine{}
	taxOrder := []string{}
	taxMap := map[string]numeric.Decimal{}
	payRows := []InvoicePaymentRow{}
	sub := numeric.MustParse("0.00")
	taxTot := numeric.MustParse("0.00")
	paidTot := numeric.MustParse("0.00")

	for _, l := range lines {
		if l.ReversalOfID != nil || reversed[l.ID] {
			continue
		}
		switch l.Kind {
		case models.TransactionCharge, models.TransactionAdjustment:
			sub = sub.Add(l.Amount)
			charges = append(charges, InvoiceLine{
				ServiceDate: l.ServiceDate.String(), Description: l.Description,
				Quantity: l.Quantity, UnitAmount: l.UnitAmount.Round(2).String(), Amount: l.Amount.Round(2).String(),
			})
		case models.TransactionTax:
			taxTot = taxTot.Add(l.Amount)
			if _, ok := taxMap[l.Description]; !ok {
				taxOrder = append(taxOrder, l.Description)
				taxMap[l.Description] = numeric.MustParse("0.00")
			}
			taxMap[l.Description] = taxMap[l.Description].Add(l.Amount)
		case models.TransactionPayment, models.TransactionRefund:
			paidTot = paidTot.Add(l.Amount)
			docNo, method := "", ""
			if p, ok := payByLine[l.ID]; ok {
				docNo = p.DocumentNumber()
				method = string(p.Method)
			}
			payRows = append(payRows, InvoicePaymentRow{
				Date: l.ServiceDate.String(), DocumentNo: docNo, Method: method,
				Description: l.Description, Amount: l.Amount.Round(2).String(),
			})
		}
	}

	taxRows := make([]InvoiceTaxRow, 0, len(taxOrder))
	for _, name := range taxOrder {
		taxRows = append(taxRows, InvoiceTaxRow{Name: name, Amount: taxMap[name].Round(2).String()})
	}
	return charges, taxRows, payRows, sub, taxTot, paidTot
}
