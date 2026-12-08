package bukku

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/models"
)

// BillingGateway extends the existing Bukku client with company billing operations.
type BillingGateway interface {
	Accounts(context.Context, Credentials) (map[string]int64, error)
	CreateCustomer(context.Context, Credentials, Customer) (string, error)
	FindCustomer(context.Context, Credentials, string) (string, error)
	CreateSale(context.Context, Credentials, models.AccountingDocumentKind, Sale) (string, error)
	FindSale(context.Context, Credentials, models.AccountingDocumentKind, SaleReference) (string, error)
	VoidSale(context.Context, Credentials, models.AccountingDocumentKind, string) error
}

type Customer struct {
	Code   string   `json:"contact_code"`
	Name   string   `json:"legal_name"`
	Entity string   `json:"entity_type"`
	Types  []string `json:"types"`
	Emails []string `json:"emails,omitempty"`
	Phones []string `json:"phones,omitempty"`
}

type SaleReference struct {
	ContactID int64     `json:"contact_id"`
	Date      date.Date `json:"date"`
	Number    string    `json:"number2"`
}

type Sale struct {
	SaleReference
	Currency     string        `json:"currency_code"`
	ExchangeRate int           `json:"exchange_rate"`
	Status       string        `json:"status"`
	Description  string        `json:"description"`
	PaymentMode  string        `json:"payment_mode,omitempty"`
	TaxMode      string        `json:"tax_mode,omitempty"`
	Forms        []SaleLine    `json:"form_items,omitempty"`
	Terms        []SaleTerm    `json:"term_items,omitempty"`
	Links        []SaleLink    `json:"link_items,omitempty"`
	Deposits     []SaleDeposit `json:"deposit_items,omitempty"`
	Amount       *json.Number  `json:"amount,omitempty"`
}

type SaleLine struct {
	AccountID   int64       `json:"account_id"`
	Quantity    int         `json:"quantity"`
	Description string      `json:"description"`
	UnitPrice   json.Number `json:"unit_price"`
}

type SaleTerm struct {
	Date       date.Date `json:"date"`
	PaymentDue string    `json:"payment_due"`
}

type SaleLink struct {
	TargetID int64           `json:"target_transaction_id"`
	Amount   numeric.Decimal `json:"-"`
}

func (l SaleLink) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		TargetID int64       `json:"target_transaction_id"`
		Amount   json.Number `json:"apply_amount"`
	}{l.TargetID, json.Number(l.Amount.Round(2).String())})
}

type SaleDeposit struct {
	AccountID int64       `json:"account_id"`
	Amount    json.Number `json:"amount"`
	Number    string      `json:"number"`
}

func salesPath(kind models.AccountingDocumentKind) string {
	switch kind {
	case models.AccountingCreditNote:
		return "/sales/credit_notes"
	case models.AccountingReceipt:
		return "/sales/payments"
	default:
		return "/sales/invoices"
	}
}

func (g *HTTPGateway) CreateCustomer(ctx context.Context, c Credentials, input Customer) (string, error) {
	res, err := request(c).JSON(input).Post(ctx, g.base(c.Sandbox)+"/contacts")
	const operation = "customer creation"
	if err := check(operation, res, err); err != nil {
		return "", err
	}
	output, err := res.JSON[struct {
		Contact struct {
			ID int64 `json:"id"`
		} `json:"contact"`
	}]()
	return confirmedID(operation, output.Contact.ID, err)
}

func (g *HTTPGateway) CreateSale(ctx context.Context, c Credentials, kind models.AccountingDocumentKind, input Sale) (string, error) {
	res, err := request(c).JSON(input).Post(ctx, g.base(c.Sandbox)+salesPath(kind))
	const operation = "company document creation"
	if err := check(operation, res, err); err != nil {
		return "", err
	}
	output, err := res.JSON[saleResponse]()
	return confirmedID(operation, output.Transaction.ID, err)
}

func confirmedID(operation string, id int64, err error) (string, error) {
	if err != nil || id <= 0 {
		return "", &APIError{Operation: operation}
	}
	return strconv.FormatInt(id, 10), nil
}

type saleResponse struct {
	Transaction struct {
		ID     int64  `json:"id"`
		Status string `json:"status"`
	} `json:"transaction"`
}

func (g *HTTPGateway) VoidSale(ctx context.Context, c Credentials, kind models.AccountingDocumentKind, externalID string) error {
	path := g.base(c.Sandbox) + salesPath(kind) + "/" + url.PathEscape(externalID)
	res, err := request(c).JSON(map[string]string{
		"status": "void", "void_reason": "Company billing changed in Roommah.",
	}).Patch(ctx, path)
	if err := check("company document void", res, err); err != nil {
		// A previous attempt may have voided the document before its response was lost.
		found, lookupErr := request(c).Get(ctx, path)
		if check("company document lookup", found, lookupErr) == nil {
			data, decodeErr := found.JSON[saleResponse]()
			if decodeErr == nil && fmt.Sprint(data.Transaction.ID) == externalID && data.Transaction.Status == "void" {
				return nil
			}
		}
		return err
	}
	return nil
}
