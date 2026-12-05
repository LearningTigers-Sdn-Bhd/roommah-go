package actions

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

const (
	BankUpdatedByOwner    = "owner"
	BankUpdatedByOperator = "operator"
)

var (
	ErrBankNameRequired     = errors.New("enter the bank name")
	ErrAccountNameRequired  = errors.New("enter the account holder name")
	ErrAccountNumberInvalid = errors.New("use letters, numbers, spaces and dashes only (4 to 40 characters)")
	ErrSwiftCodeInvalid     = errors.New("a SWIFT code is 8 or 11 letters and numbers")

	bankAccountNumberPattern = regexp.MustCompile(`^[A-Za-z0-9 -]{4,40}$`)
	swiftCodePattern         = regexp.MustCompile(`^[A-Za-z0-9]{8}([A-Za-z0-9]{3})?$`)
)

type BankAccountInput struct {
	BankName      string
	AccountName   string
	AccountNumber string
	SwiftCode     *string
}

type MaskedBankAccountView struct {
	BankName      string  `json:"bankName"`
	AccountName   string  `json:"accountName"`
	AccountNumber string  `json:"accountNumber"`
	SwiftCode     *string `json:"swiftCode"`
}

type BankHistoryChange struct {
	Field string  `json:"field"`
	From  *string `json:"from"`
	To    *string `json:"to"`
}

type BankHistoryEntry struct {
	By        string              `json:"by"`
	ChangedAt string              `json:"changedAt"`
	Changes   []BankHistoryChange `json:"changes"`
}

func SaveUnitOwnerBankAccount(ctx context.Context, prop *models.Property, actor *models.User, ownerID int64, input BankAccountInput, by string) (bool, error) {
	bankName, accountName, accountNumber, swift, err := validateBankInput(input)
	if err != nil {
		return false, err
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (bool, error) {
		owner, err := lockUnitOwner(ctx, prop.ID, ownerID)
		if err != nil {
			return false, err
		}
		if owner.IsArchived() {
			return false, ErrUnitOwnerArchived
		}
		return persistBankAccountTx(ctx, prop.ID, actor, owner.ID, bankName, accountName, accountNumber, swift, by)
	})
}

func validateBankInput(input BankAccountInput) (string, string, string, *string, error) {
	bankName := strings.TrimSpace(input.BankName)
	accountName := strings.TrimSpace(input.AccountName)
	accountNumber := strings.TrimSpace(input.AccountNumber)
	if bankName == "" {
		return "", "", "", nil, ErrBankNameRequired
	}
	if accountName == "" {
		return "", "", "", nil, ErrAccountNameRequired
	}
	if !bankAccountNumberPattern.MatchString(accountNumber) {
		return "", "", "", nil, ErrAccountNumberInvalid
	}
	var swift *string
	if input.SwiftCode != nil && strings.TrimSpace(*input.SwiftCode) != "" {
		upper := strings.ToUpper(strings.TrimSpace(*input.SwiftCode))
		if !swiftCodePattern.MatchString(upper) {
			return "", "", "", nil, ErrSwiftCodeInvalid
		}
		swift = &upper
	}
	return bankName, accountName, accountNumber, swift, nil
}

func persistBankAccountTx(
	ctx context.Context,
	propertyID int64,
	actor *models.User,
	ownerID int64,
	bankName, accountName, accountNumber string,
	swift *string,
	by string,
) (bool, error) {
	existing, err := db.SelectOne[models.UnitOwnerBankAccount](ctx, "select * from unit_owner_bank_accounts where unit_owner_id = ? and property_id = ? for update", ownerID, propertyID)
	hasExisting := err == nil
	if err != nil && !db.IsNotFound(err) {
		return false, err
	}

	var oldPlain string
	if hasExisting {
		oldPlain, err = crypt.DecryptString(ctx, existing.AccountNumberEncrypted)
		if err != nil {
			return false, err
		}
	}

	changes := diffBankAccount(hasExisting, existing, oldPlain, bankName, accountName, accountNumber, swift)
	if len(changes) == 0 {
		return false, nil
	}

	encrypted, err := crypt.EncryptString(ctx, accountNumber)
	if err != nil {
		return false, err
	}
	var updatedBy *int64
	if actor != nil {
		updatedBy = new(actor.ID)
	}

	if hasExisting {
		existing.BankName, existing.AccountName = bankName, accountName
		existing.AccountNumberEncrypted, existing.AccountNumberLast4 = encrypted, models.ExtractAccountLast4(accountNumber)
		existing.SwiftCode, existing.UpdatedBy = swift, updatedBy
		if err := model.Save(ctx, &existing); err != nil {
			return false, err
		}
	} else {
		created := models.UnitOwnerBankAccount{
			PropertyID: propertyID, UnitOwnerID: ownerID, BankName: bankName, AccountName: accountName,
			AccountNumberEncrypted: encrypted, AccountNumberLast4: models.ExtractAccountLast4(accountNumber),
			SwiftCode: swift, UpdatedBy: updatedBy,
		}
		if err := model.Create(ctx, &created); err != nil {
			return false, err
		}
	}

	// Never write plaintext account number into activity_logs; changes holds masked values only.
	err = core.LogActivity(ctx, new(propertyID), actor, "unit_owner.bank_account_changed", "unit_owner", ownerID, map[string]any{
		"by": by, "changes": changes,
	})
	return true, err
}

func RevealUnitOwnerBankAccount(ctx context.Context, prop *models.Property, actor *models.User, ownerID int64) (string, error) {
	acct, err := model.Query[models.UnitOwnerBankAccount]().
		WhereEq("property_id", prop.ID).WhereEq("unit_owner_id", ownerID).First(ctx)
	if err != nil {
		return "", err
	}
	plain, err := crypt.DecryptString(ctx, acct.AccountNumberEncrypted)
	if err != nil {
		return "", err
	}
	// Audit every reveal without ever writing the account number into logs.
	if err := core.LogActivity(ctx, new(prop.ID), actor, "unit_owner.bank_account_revealed", "unit_owner", ownerID, map[string]any{
		"bank_account_id": acct.ID, "last4": acct.AccountNumberLast4,
	}); err != nil {
		return "", err
	}
	return plain, nil
}

func GetOwnerBankForSelf(ctx context.Context, propertyID, ownerID int64) (*MaskedBankAccountView, error) {
	acct, err := model.Query[models.UnitOwnerBankAccount]().
		WhereEq("property_id", propertyID).WhereEq("unit_owner_id", ownerID).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	plain, err := crypt.DecryptString(ctx, acct.AccountNumberEncrypted)
	if err != nil {
		return nil, err
	}
	return &MaskedBankAccountView{
		BankName:      acct.BankName,
		AccountName:   acct.AccountName,
		AccountNumber: plain,
		SwiftCode:     acct.SwiftCode,
	}, nil
}

func GetOwnerBankHistory(ctx context.Context, propertyID, ownerID int64) ([]BankHistoryEntry, error) {
	logs, err := model.Query[models.ActivityLog]().
		WhereEq("property_id", propertyID).
		WhereEq("subject_type", "unit_owner").
		WhereEq("subject_id", ownerID).
		WhereEq("event", "unit_owner.bank_account_changed").
		OrderByDesc("id").
		Limit(10).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	out := make([]BankHistoryEntry, 0, len(logs))
	for _, entry := range logs {
		var by string
		var changes []BankHistoryChange
		if entry.Properties != nil {
			props := entry.Properties.V
			if v, ok := props["by"].(string); ok {
				by = v
			}
			if raw, ok := props["changes"]; ok {
				if encoded, err := json.Marshal(raw); err == nil {
					_ = json.Unmarshal(encoded, &changes)
				}
			}
		}
		out = append(out, BankHistoryEntry{
			By:        by,
			ChangedAt: entry.CreatedAt.Format("2006-01-02 15:04"),
			Changes:   changes,
		})
	}
	return out, nil
}

func diffBankAccount(
	hasExisting bool,
	existing models.UnitOwnerBankAccount,
	oldPlain, bankName, accountName, accountNumber string,
	swift *string,
) []BankHistoryChange {
	var changes []BankHistoryChange
	compare := func(label string, oldVal, newVal *string) {
		o, n := "", ""
		if oldVal != nil {
			o = *oldVal
		}
		if newVal != nil {
			n = *newVal
		}
		if o != n {
			changes = append(changes, BankHistoryChange{Field: label, From: oldVal, To: newVal})
		}
	}

	var oldBank, oldName, oldNumMasked, oldSwift *string
	if hasExisting {
		oldBank = new(existing.BankName)
		oldName = new(existing.AccountName)
		oldNumMasked = new(models.MaskBankAccountNumber(oldPlain))
		oldSwift = existing.SwiftCode
	}
	compare("Bank name", oldBank, new(bankName))
	compare("Account name", oldName, new(accountName))
	if !hasExisting || oldPlain != accountNumber {
		changes = append(changes, BankHistoryChange{
			Field: "Account number",
			From:  oldNumMasked,
			To:    new(models.MaskBankAccountNumber(accountNumber)),
		})
	}
	compare("SWIFT code", oldSwift, swift)
	return changes
}
