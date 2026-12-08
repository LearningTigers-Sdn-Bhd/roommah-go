package ledger

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions/core"
	"app/models"
)

const CityLedgerSource = "city_ledger"

var (
	ErrNoCompanyPayer             = errors.New("Choose a company payer on a Master or Third-party folio before settling.")
	ErrDirectBillNotAllowed       = errors.New("The company must be active and enabled for direct billing.")
	ErrNothingToSettle            = errors.New("The folio needs a positive balance to settle to the city ledger.")
	ErrNoArBusinessDate           = errors.New("Open the property’s business date before changing an AR document.")
	ErrFolioHasArInvoice          = errors.New("This folio has a live AR invoice. Issue a credit note or use Void invoice and reopen.")
	ErrMasterHasArInvoice         = errors.New("The Master folio has a live AR invoice. Void the invoice before changing the company.")
	ErrFolioSettledToCityLedger   = errors.New("This folio is settled to the city ledger. Route the late charge to a new Third-party folio for the company.")
	ErrCityLedgerReversalRequired = errors.New("Reverse the void invoice’s City ledger line on this folio first.")
)

func SettleToCityLedger(ctx context.Context, prop *models.Property, actor *models.User, folioID int64) (models.ArInvoice, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.ArInvoice, error) {
		folio, err := lockFolioByID(ctx, prop.ID, folioID)
		if err != nil {
			return models.ArInvoice{}, err
		}
		company, balance, err := checkCityLedgerSettlement(ctx, prop, folio)
		if err != nil {
			return models.ArInvoice{}, err
		}
		return settleCityLedgerTx(ctx, prop, actor, folio, company, balance)
	})
}

func checkCityLedgerSettlement(ctx context.Context, prop *models.Property, folio models.Folio) (models.Company, numeric.Decimal, error) {
	if err := checkFolioCanClose(ctx, prop, folio); err != nil {
		return models.Company{}, numeric.Decimal{}, err
	}
	if folio.PayerCompanyID == nil || (folio.MasterStayGroupID == nil && folio.ThirdPartyStayGroupID == nil) {
		return models.Company{}, numeric.Decimal{}, ErrNoCompanyPayer
	}
	company, err := db.SelectOne[models.Company](ctx, "select * from companies where property_id = ? and id = ? for share", prop.ID, *folio.PayerCompanyID)
	if db.IsNotFound(err) {
		return company, numeric.Decimal{}, ErrNoCompanyPayer
	}
	if err != nil {
		return company, numeric.Decimal{}, err
	}
	if company.Status != models.CompanyActive || !company.DirectBillEnabled {
		return company, numeric.Decimal{}, ErrDirectBillNotAllowed
	}
	if err := ensureArBusinessDate(ctx, prop); err != nil {
		return company, numeric.Decimal{}, err
	}
	balance, err := FolioBalance(ctx, folio.ID)
	if err == nil && balance.Sign() <= 0 {
		err = ErrNothingToSettle
	}
	return company, balance, err
}

func settleCityLedgerTx(ctx context.Context, prop *models.Property, actor *models.User, folio models.Folio, company models.Company, balance numeric.Decimal) (models.ArInvoice, error) {
	if err := assignFolioInvoiceNumber(ctx, prop, &folio); err != nil {
		return models.ArInvoice{}, err
	}
	invoice, err := createArInvoiceFromFolioTx(ctx, prop, actor, folio, company, balance)
	if err != nil {
		return invoice, err
	}
	if err := postCityLedgerLineTx(ctx, prop, actor, invoice); err != nil {
		return invoice, err
	}
	if _, err := closeLockedFolioTx(ctx, prop, actor, folio); err != nil {
		return invoice, err
	}
	err = logArDocument(ctx, actor, invoice, "ar_invoice.created")
	return invoice, err
}

func createArInvoiceFromFolioTx(ctx context.Context, prop *models.Property, actor *models.User, folio models.Folio, company models.Company, balance numeric.Decimal) (models.ArInvoice, error) {
	terms := 0
	if company.PaymentTermsDays != nil {
		terms = *company.PaymentTermsDays
	}
	invoice := models.ArInvoice{
		PropertyID: prop.ID, CompanyID: company.ID, FolioID: &folio.ID, Type: models.ArInvoiceSale,
		Number: *folio.InvoiceNumber, IssuedOn: prop.BusinessDate, DueOn: new(prop.BusinessDate.AddDays(terms)),
		Amount: balance, Status: models.ArInvoiceOpen, CreatedBy: actor.ID,
	}
	err := model.Create(ctx, &invoice)
	return invoice, err
}

func postCityLedgerLineTx(ctx context.Context, prop *models.Property, actor *models.User, invoice models.ArInvoice) error {
	count, err := db.SelectOne[int](ctx, `select count(*) from folio_lines
		where folio_id = ? and source_type = ? and reversal_of_id is null`, *invoice.FolioID, CityLedgerSource)
	if err != nil {
		return err
	}
	return model.Create(ctx, &models.FolioLine{
		FolioID: *invoice.FolioID, Kind: models.TransactionPayment, Description: "City ledger", Quantity: 1,
		Amount: invoice.Amount.Neg(), UnitAmount: invoice.Amount.Neg(), PostingDate: prop.BusinessDate, ServiceDate: prop.BusinessDate,
		SourceType: new(CityLedgerSource), SourceID: &invoice.ID, UserID: &actor.ID,
		IdempotencyKey: fmt.Sprintf("city-ledger:%d:%d", *invoice.FolioID, count+1),
	})
}

func ensureArBusinessDate(ctx context.Context, prop *models.Property) error {
	_, err := db.SelectOne[int64](ctx, "select id from business_dates where property_id = ? and date = ? for share", prop.ID, prop.BusinessDate)
	if db.IsNotFound(err) {
		return ErrNoArBusinessDate
	}
	if err != nil {
		return err
	}
	return EnsureBusinessDateOpen(ctx, prop.ID, prop.BusinessDate)
}

func FolioHasArInvoice(ctx context.Context, propertyID, folioID int64) (bool, error) {
	return db.SelectOne[bool](ctx, `select exists (select 1 from ar_invoices where property_id = ? and folio_id = ? and type = 'invoice' and status <> 'void')`, propertyID, folioID)
}

func requireChargeFolioOpen(ctx context.Context, propertyID int64, folio models.Folio) error {
	if folio.Status == models.FolioOpen {
		return nil
	}
	live, err := FolioHasArInvoice(ctx, propertyID, folio.ID)
	if err != nil {
		return err
	}
	if live {
		return ErrFolioSettledToCityLedger
	}
	return ErrFolioNotOpen
}

func hasUnreversedVoidCityLedgerLine(ctx context.Context, propertyID, folioID int64) (bool, error) {
	return db.SelectOne[bool](ctx, `select exists (
		select 1 from folio_lines l join ar_invoices a on a.id = l.source_id and a.folio_id = l.folio_id
		where a.property_id = ? and a.folio_id = ? and a.status = 'void' and l.source_type = 'city_ledger' and l.reversal_of_id is null
		and not exists (select 1 from folio_lines r where r.folio_id = l.folio_id and r.reversal_of_id = l.id)
	)`, propertyID, folioID)
}

func logArDocument(ctx context.Context, actor *models.User, doc models.ArInvoice, event string) error {
	if err := core.LogActivity(ctx, &doc.PropertyID, actor, event, "company", doc.CompanyID, map[string]any{
		"ar_invoice_id": doc.ID, "number": doc.Number, "amount": doc.Amount.String(), "type": doc.Type,
		"folio_id": doc.FolioID, "credit_for_invoice_id": doc.CreditForInvoiceID, "reason": doc.Reason, "due_on": doc.DueOn,
	}); err != nil {
		return err
	}
	return queueCompanyBillingAfterCommit(ctx, doc.PropertyID)
}
