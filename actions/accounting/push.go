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

type pushAttempt struct {
	connection models.AccountingConnection
	property   models.Property
	day        models.BusinessDate
	sync       models.AccountingSync
}

func PushDailyJournal(ctx context.Context, propertyID, businessDateID int64) error {
	lock := cache.Lock(fmt.Sprintf("accounting:%d:%d", propertyID, businessDateID), 2*time.Minute)
	acquired, err := lock.Acquire(ctx)
	if err != nil || !acquired {
		return err
	}
	defer lock.Release(context.WithoutCancel(ctx))
	attempt, err := beginPush(ctx, propertyID, businessDateID)
	if err != nil || attempt.sync.ID == 0 || attempt.sync.Status.Final() {
		return err
	}
	return sendJournal(ctx, attempt)
}

func beginPush(ctx context.Context, propertyID, businessDateID int64) (pushAttempt, error) {
	var attempt pushAttempt
	p, err := model.Find[models.Property](ctx, propertyID)
	if err != nil {
		return attempt, err
	}
	active, err := Active(ctx, &p)
	if err != nil || !active {
		return attempt, err
	}
	connection, err := Connection(ctx, p.ID)
	if err != nil || !Ready(ctx, connection) {
		return attempt, err
	}
	day, err := model.Query[models.BusinessDate]().WhereEq("property_id", p.ID).Find(ctx, businessDateID)
	if err != nil || day.Status != models.BusinessDateClosed {
		return attempt, err
	}
	row, err := startSync(ctx, p, day)
	return pushAttempt{connection, p, day, row}, err
}

func sendJournal(ctx context.Context, attempt pushAttempt) error {
	row := attempt.sync
	gateway, creds, err := provider(ctx, attempt.connection)
	if err != nil {
		return failPush(ctx, attempt, err, false)
	}
	if row.SentAt != nil {
		return reconcilePush(ctx, attempt, gateway, creds)
	}
	journal, err := BuildJournal(ctx, &attempt.property, attempt.day.Date, attempt.connection.GuestAccountCode)
	if err != nil {
		return failPush(ctx, attempt, err, false)
	}
	if len(journal.Lines) == 0 {
		return completePush(ctx, row, models.AccountingSkipped, "")
	}
	accounts, err := loadJournalAccounts(ctx, gateway, creds, journal)
	if err != nil {
		return failPush(ctx, attempt, err, false)
	}
	journal.Reference = row.IdempotencyKey
	if err := markSending(ctx, row, attempt.connection, companyDigest(creds)); err != nil {
		return failPush(ctx, attempt, err, false)
	}
	external, err := gateway.Push(ctx, creds, journal, accounts)
	if err != nil {
		return failPush(ctx, attempt, err, bukku.Definitive(err))
	}
	return completePush(ctx, row, models.AccountingPushed, external)
}

func loadJournalAccounts(ctx context.Context, gateway bukku.Gateway, creds bukku.Credentials, journal bukku.Journal) (map[string]int64, error) {
	codes := make([]string, len(journal.Lines))
	for i, line := range journal.Lines {
		codes[i] = line.AccountCode
	}
	accounts, err := gateway.Accounts(ctx, creds)
	if err != nil {
		return nil, err
	}
	return accounts, checkAccounts(codes, accounts)
}

func reconcilePush(ctx context.Context, attempt pushAttempt, gateway bukku.Gateway, creds bukku.Credentials) error {
	row := attempt.sync
	if row.CompanyDigest == nil || *row.CompanyDigest != companyDigest(creds) {
		return failPush(ctx, attempt, ErrConnectionChanged, false)
	}
	external, err := gateway.Find(ctx, creds, attempt.day.Date, row.IdempotencyKey)
	if err != nil || external == "" {
		return failPush(ctx, attempt, errors.Join(ErrPendingConfirmation, err), false)
	}
	return completePush(ctx, row, models.AccountingPushed, external)
}

func FindSync(ctx context.Context, propertyID, syncID int64) (models.AccountingSync, error) {
	return model.Query[models.AccountingSync]().WhereEq("property_id", propertyID).Find(ctx, syncID)
}
