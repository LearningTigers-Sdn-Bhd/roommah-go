package accounting

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/model"

	"app/integrations/bukku"
	"app/models"
)

const billingProvider = "bukku"

var (
	ErrBillingBusy                = errors.New("A company billing sync is already running. Try again shortly.")
	errBillingDestination         = errors.New("This company billing record belongs to a different Bukku company or environment. Restore that connection to continue.")
	errBillingUnconfirmed         = errors.New("Bukku has not confirmed this document. Check the reference in Bukku and sync again to retry the lookup.")
	errBillingCustomerUnconfirmed = errors.New("Bukku has not confirmed this customer. Check the Roommah customer code in Bukku and sync again to retry the lookup.")
)

type BillingResult struct {
	Changed int
	Failed  int
}

type billingSync struct {
	property    models.Property
	connection  models.AccountingConnection
	gateway     bukku.BillingGateway
	credentials bukku.Credentials
	digest      string
	accounts    map[string]int64
	accountErr  error
	customers   map[int64]billingCustomerResult
	result      BillingResult
}

func CompanyBillingEnabled(ctx context.Context, conn models.AccountingConnection) bool {
	return conn.PushCompanyBilling && conn.CompanyBillingSince != nil && Ready(ctx, conn)
}

func ReconcileCompanyBilling(ctx context.Context, propertyID int64) (BillingResult, error) {
	p, err := model.Find[models.Property](ctx, propertyID)
	if err != nil {
		return BillingResult{}, err
	}
	active, err := Active(ctx, &p)
	if err != nil || !active {
		return BillingResult{}, err
	}
	lock := cache.Lock(fmt.Sprintf("accounting:billing:%d", propertyID), 5*time.Minute)
	acquired, err := lock.Acquire(ctx)
	if err != nil {
		return BillingResult{}, err
	}
	if !acquired {
		return BillingResult{}, ErrBillingBusy
	}
	defer lock.Release(context.WithoutCancel(ctx))

	ctx, cancel := context.WithTimeout(ctx, 4*time.Minute)
	defer cancel()
	conn, err := Connection(ctx, propertyID)
	if err != nil || !CompanyBillingEnabled(ctx, conn) {
		return BillingResult{}, err
	}
	gateway, credentials, err := provider(ctx, conn)
	if err != nil {
		return BillingResult{}, err
	}
	billing, ok := gateway.(bukku.BillingGateway)
	if !ok {
		return BillingResult{}, errors.New("The configured Bukku client does not support company billing.")
	}
	s := billingSync{
		property: p, connection: conn, gateway: billing, credentials: credentials,
		digest: companyDigest(credentials), customers: make(map[int64]billingCustomerResult),
	}
	err = s.reconcile(ctx)
	return s.result, err
}

func (s *billingSync) reconcile(ctx context.Context) error {
	invoices, err := s.invoiceTargets(ctx)
	if err != nil {
		return err
	}
	if err := s.syncInvoices(ctx, invoices, models.AccountingInvoice, false); err != nil {
		return err
	}
	if err := s.syncInvoices(ctx, invoices, models.AccountingCreditNote, true); err != nil {
		return err
	}
	receipts, err := s.prepareReceipts(ctx)
	if err != nil {
		return err
	}
	if err := s.syncInvoices(ctx, invoices, models.AccountingCreditNote, false); err != nil {
		return err
	}
	for _, receipt := range receipts {
		if err := s.createDocument(ctx, receipt.target, receipt.document); err != nil {
			return err
		}
	}
	// Bukku can require applied credits and payments to be removed before the invoice can be voided.
	return s.syncInvoices(ctx, invoices, models.AccountingInvoice, true)
}
