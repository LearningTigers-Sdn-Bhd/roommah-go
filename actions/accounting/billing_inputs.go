package accounting

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/integrations/bukku"
	"app/models"
)

type billingTarget struct {
	kind        models.AccountingDocumentKind
	invoiceID   *int64
	paymentID   *int64
	companyID   int64
	number      string
	date        date.Date
	due         *date.Date
	description string
	amount      numeric.Decimal
	links       []bukku.SaleLink
	code        string
	account     *string
	wanted      bool
}

func (b billingTarget) key() string {
	if b.invoiceID != nil {
		return fmt.Sprintf("%s:%d", b.kind, *b.invoiceID)
	}
	return fmt.Sprintf("%s:%d", b.kind, *b.paymentID)
}

func (b billingTarget) hash(currency string) string {
	// These fields can change the posting. Contact and the document identity
	// are fixed by their scoped rows, including across receipt replacements.
	data, _ := json.Marshal([]any{b.number, b.date, b.due, b.description, b.amount.Round(2).String(), currency, b.account, b.links})
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func (b billingTarget) reference(customer string) (bukku.SaleReference, error) {
	id, err := strconv.ParseInt(customer, 10, 64)
	if err != nil || id <= 0 || len([]rune(b.number)) > 50 {
		return bukku.SaleReference{}, fmt.Errorf("Check the Bukku customer and document reference for %s.", b.number)
	}
	return bukku.SaleReference{ContactID: id, Date: b.date, Number: b.number}, nil
}

func (b billingTarget) sale(ref bukku.SaleReference, currency string, accountID int64) bukku.Sale {
	out := bukku.Sale{SaleReference: ref, Currency: currency, ExchangeRate: 1, Status: "ready",
		Description: b.description, Links: b.links}
	value := json.Number(b.amount.Round(2).String())
	switch b.kind {
	case models.AccountingReceipt:
		out.Amount = &value
		out.Deposits = []bukku.SaleDeposit{{AccountID: accountID, Amount: value, Number: b.number}}
	default:
		out.TaxMode = "exclusive"
		out.Forms = []bukku.SaleLine{{AccountID: accountID, Quantity: 1, Description: b.description, UnitPrice: value}}
		if b.kind == models.AccountingInvoice {
			out.PaymentMode = "credit"
			due := b.date
			if b.due != nil {
				due = *b.due
			}
			out.Terms = []bukku.SaleTerm{{Date: due, PaymentDue: "100%"}}
		}
	}
	return out
}

func (s *billingSync) accountID(ctx context.Context, b billingTarget) (int64, error) {
	if b.account == nil || *b.account == "" {
		return 0, fmt.Errorf("Map %s to a Bukku account on the Accounts tab.", b.code)
	}
	if s.accounts == nil && s.accountErr == nil {
		s.accounts, s.accountErr = s.gateway.Accounts(ctx, s.credentials)
	}
	if s.accountErr != nil {
		return 0, safeBillingError(s.accountErr)
	}
	id := s.accounts[*b.account]
	if id <= 0 {
		return 0, fmt.Errorf("The Bukku account mapped to %s is unavailable. Check the Accounts tab.", b.code)
	}
	return id, nil
}

type billingInvoice struct {
	models.ArInvoice
	Account *string
}

func (s *billingSync) invoiceTargets(ctx context.Context) ([]billingInvoice, error) {
	return db.Select[billingInvoice](ctx, `
		select i.*, t.gl_account_code account
		from ar_invoices i
		left join transaction_codes t on t.property_id = i.property_id and t.system_key = 'direct_bill_payment'
		left join accounting_documents d on d.property_id = i.property_id and d.ar_invoice_id = i.id and d.provider = ?
		where i.property_id = ? and i.issued_on >= ? and not i.migrated
			and ((i.status = 'void' and d.status <> 'voided') or
				(i.status <> 'void' and (d.status is distinct from 'pushed' or d.company_digest is distinct from ?)))
		order by i.id
	`, billingProvider, s.property.ID, *s.connection.CompanyBillingSince, s.digest)
}

func (s *billingSync) syncInvoices(ctx context.Context, invoices []billingInvoice, kind models.AccountingDocumentKind, void bool) error {
	for _, invoice := range invoices {
		if string(invoice.Type) != string(kind) || (invoice.Status == models.ArInvoiceVoid) != void {
			continue
		}
		target, err := s.invoiceTarget(ctx, invoice, kind, !void)
		if err != nil {
			return err
		}
		doc, err := s.prepareDocument(ctx, target)
		if err != nil {
			return err
		}
		if doc.ID != 0 {
			if err := s.createDocument(ctx, target, doc); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *billingSync) invoiceTarget(ctx context.Context, i billingInvoice, kind models.AccountingDocumentKind, wanted bool) (billingTarget, error) {
	b := billingTarget{kind: kind, invoiceID: &i.ID, companyID: i.CompanyID, number: i.Number, date: i.IssuedOn,
		due: i.DueOn, description: "City ledger " + i.Number, amount: i.Amount.Abs(), code: "DIRECT_BILL", account: i.Account, wanted: wanted}
	if kind != models.AccountingCreditNote || !wanted {
		return b, nil
	}
	if i.Reason != nil {
		b.description = billingDescription(*i.Reason)
	}
	parent, err := db.SelectOne[int64](ctx, `
		select d.external_id::bigint from accounting_documents d
		join ar_invoices i on i.property_id = d.property_id and i.id = d.ar_invoice_id
		where d.property_id = ? and d.ar_invoice_id = ? and d.provider = ? and d.company_digest = ?
		  and d.kind = 'invoice' and d.status = 'pushed' and i.status <> 'void'
	`, s.property.ID, i.CreditForInvoiceID, billingProvider, s.digest)
	if db.IsNotFound(err) {
		// Wait for the parent without treating the missing prerequisite as a void.
		b.wanted = false
		b.invoiceID = nil
		return b, nil
	}
	b.links = []bukku.SaleLink{{TargetID: parent, Amount: b.amount}}
	return b, err
}

func billingDescription(description string) string {
	count := 0
	for i := range description {
		if count == 255 {
			return description[:i]
		}
		count++
	}
	return description
}
