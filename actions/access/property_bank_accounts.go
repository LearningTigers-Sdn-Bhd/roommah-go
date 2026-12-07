package access

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

var (
	ErrBankAccountNumber = errors.New("another bank account already uses this number")
	ErrBankAccountSWIFT  = errors.New("enter an 8- or 11-character SWIFT code")
	bankSWIFTPattern     = regexp.MustCompile(`^[A-Z0-9]{8}([A-Z0-9]{3})?$`)
)

type BankAccountInput struct {
	BankName      string  `json:"bank_name"`
	AccountName   string  `json:"account_name"`
	AccountNumber string  `json:"account_number"`
	SWIFTCode     *string `json:"swift_code"`
	Active        bool    `json:"active"`
}

func SaveBankAccount(ctx context.Context, propertyID, id int64, actor *models.User, input BankAccountInput) error {
	if input.SWIFTCode != nil {
		code := strings.ToUpper(strings.Join(strings.Fields(*input.SWIFTCode), ""))
		input.SWIFTCode = nil
		if code != "" {
			if !bankSWIFTPattern.MatchString(code) {
				return ErrBankAccountSWIFT
			}
			input.SWIFTCode = &code
		}
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockCatalogueProperty(ctx, propertyID); err != nil {
			return err
		}
		account := models.PropertyBankAccount{PropertyID: propertyID}
		if id != 0 {
			existing, err := bankAccount(ctx, propertyID, id)
			if err != nil {
				return err
			}
			account = existing
		}
		return persistBankAccount(ctx, actor, account, input)
	})
}

func persistBankAccount(ctx context.Context, actor *models.User, account models.PropertyBankAccount, in BankAccountInput) error {
	bank, holder, number := strings.TrimSpace(in.BankName), strings.TrimSpace(in.AccountName), strings.TrimSpace(in.AccountNumber)
	if account.BankName == bank && account.AccountName == holder && account.AccountNumber == number &&
		account.Active == in.Active && sameSWIFT(account.SWIFTCode, in.SWIFTCode) {
		return nil
	}
	if account.ID == 0 || (in.Active && !account.Active) {
		position, err := db.SelectOne[int](ctx, `select coalesce(max(position), 0) + 1 from property_bank_accounts where property_id = ? and active and deleted_at is null`, account.PropertyID)
		if err != nil {
			return err
		}
		account.Position = position
	}
	account.BankName, account.AccountName, account.AccountNumber = bank, holder, number
	account.SWIFTCode, account.Active = in.SWIFTCode, in.Active
	event := "bank_account.updated"
	var err error
	if account.ID == 0 {
		event = "bank_account.created"
		err = model.Create(ctx, &account)
	} else {
		err = model.Save(ctx, &account)
	}
	if err != nil {
		if db.IsUniqueViolation(err) {
			return ErrBankAccountNumber
		}
		return err
	}
	return core.LogActivity(ctx, &account.PropertyID, actor, event, "property_bank_account", account.ID, map[string]any{"active": in.Active})
}

func ArchiveBankAccount(ctx context.Context, propertyID, id int64, actor *models.User) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockCatalogueProperty(ctx, propertyID); err != nil {
			return err
		}
		account, err := bankAccount(ctx, propertyID, id)
		if err != nil {
			return err
		}
		account.DeletedAt = new(date.Now(ctx))
		account.Active = false
		if err := model.Save(ctx, &account); err != nil {
			return err
		}
		return core.LogActivity(ctx, &propertyID, actor, "bank_account.archived", "property_bank_account", id, nil)
	})
}

func bankAccount(ctx context.Context, propertyID, id int64) (models.PropertyBankAccount, error) {
	return model.Query[models.PropertyBankAccount]().WhereEq("property_id", propertyID).WhereEq("id", id).WhereNull("deleted_at").First(ctx)
}

func sameSWIFT(left, right *string) bool {
	if left == nil || right == nil {
		return left == right
	}
	return *left == *right
}
