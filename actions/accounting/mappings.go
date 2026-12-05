package accounting

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/actions/core"
	"app/models"
)

func SaveMappings(ctx context.Context, propertyID int64, actor *models.User, values map[string]string) error {
	ids := make([]int64, 0, len(values))
	mappings := make(map[int64]string, len(values))
	for key, value := range values {
		id, err := strconv.ParseInt(key, 10, 64)
		value = strings.TrimSpace(value)
		if err != nil || id <= 0 || len(value) > 40 {
			return ErrMapping
		}
		ids, mappings[id] = append(ids, id), value
	}
	slices.Sort(ids)
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockPropertyTx(ctx, propertyID); err != nil {
			return err
		}
		for _, id := range ids {
			if _, err := db.SelectOne[int64](ctx, `
                update transaction_codes set gl_account_code = nullif(?, ''), updated_at = ?
                where property_id = ? and id = ? returning id
            `, mappings[id], date.Now(ctx), propertyID, id); err != nil {
				return err
			}
		}
		if _, err := db.Exec(ctx, `
            update accounting_connections set last_error = null, last_tested_at = null, updated_at = ?
            where property_id = ?
        `, date.Now(ctx), propertyID); err != nil {
			return err
		}
		return core.LogActivity(ctx, &propertyID, actor, "accounting.mappings_saved", "property", propertyID,
			map[string]any{"updated": len(ids)})
	})
}

func TestConnection(ctx context.Context, p *models.Property, actor *models.User) error {
	connection, err := Connection(ctx, p.ID)
	if err != nil {
		return err
	}
	err = verifyMappings(ctx, connection)
	var message *string
	if err != nil {
		message = new(err.Error())
	}
	updateErr := db.Transaction(ctx, func(ctx context.Context) error {
		if _, saveErr := db.Exec(ctx, `
            update accounting_connections set last_error = ?, last_tested_at = ?
            where property_id = ? and updated_at = ?
        `, message, date.Now(ctx), p.ID, connection.UpdatedAt); saveErr != nil {
			return saveErr
		}
		return core.LogActivity(ctx, &p.ID, actor, "accounting.connection_tested", "accounting_connection", connection.ID,
			map[string]any{"success": err == nil})
	})
	return errors.Join(err, updateErr)
}

func verifyMappings(ctx context.Context, connection models.AccountingConnection) error {
	gateway, credentials, err := provider(ctx, connection)
	if err != nil {
		return err
	}
	codes, err := db.Select[string](ctx, `
        select distinct gl_account_code from transaction_codes where property_id = ? and coalesce(gl_account_code, '') <> ''
    `, connection.PropertyID)
	if err != nil {
		return err
	}
	if connection.GuestAccountCode != "" {
		codes = append(codes, connection.GuestAccountCode)
	}
	accounts, err := gateway.Accounts(ctx, credentials)
	if err != nil {
		return err
	}
	return checkAccounts(codes, accounts)
}
