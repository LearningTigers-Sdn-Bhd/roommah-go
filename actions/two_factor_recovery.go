package actions

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"math/big"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

const (
	RecoveryCodeCount    = 8
	recoveryCodeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
)

func RegenerateRecoveryCodes(ctx context.Context, user *models.User) ([]string, error) {
	if !user.HasConfirmedTwoFactor() {
		return nil, ErrTwoFactorNotConfirmed
	}

	plainCodes, encodedHashes, err := generateAndHashRecoveryCodes(ctx)
	if err != nil {
		return nil, err
	}

	now := date.Now(ctx)
	_, err = db.Exec(ctx, `
		update users
		set two_factor_recovery_codes = ?, updated_at = ?
		where id = ? and two_factor_confirmed_at is not null
	`, encodedHashes, now, user.ID)
	if err != nil {
		return nil, err
	}

	user.TwoFactorRecoveryCodes = &encodedHashes
	return plainCodes, nil
}

func ConsumeRecoveryCode(ctx context.Context, user *models.User, rawCode string) (bool, error) {
	normalized := normalizeRecoveryCode(rawCode)
	if normalized == "" || !user.HasConfirmedTwoFactor() || !user.IsActive() {
		return false, nil
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (bool, error) {
		locked, err := model.Query[models.User]().WhereEq("id", user.ID).LockForUpdate().First(ctx)
		if err != nil || !locked.HasConfirmedTwoFactor() || !locked.IsActive() || locked.TwoFactorRecoveryCodes == nil {
			return false, nil
		}

		var hashes []string
		if err := json.Unmarshal([]byte(*locked.TwoFactorRecoveryCodes), &hashes); err != nil {
			return false, err
		}

		matchedIndex := -1
		for i, hashed := range hashes {
			if hash.Check(normalized, hashed) {
				matchedIndex = i
				break
			}
		}
		if matchedIndex == -1 {
			return false, nil
		}

		remaining := append(hashes[:matchedIndex], hashes[matchedIndex+1:]...)
		nextEncoded, err := json.Marshal(remaining)
		if err != nil {
			return false, err
		}

		_, err = db.Exec(ctx, `
			update users
			set two_factor_recovery_codes = ?, updated_at = ?
			where id = ?
		`, string(nextEncoded), date.Now(ctx), user.ID)
		if err != nil {
			return false, err
		}

		return true, nil
	})
}

func generateAndHashRecoveryCodes(ctx context.Context) ([]string, string, error) {
	plain := make([]string, RecoveryCodeCount)
	hashes := make([]string, RecoveryCodeCount)

	for i := range RecoveryCodeCount {
		code, err := randomRecoveryCode()
		if err != nil {
			return nil, "", err
		}
		hashed, err := hash.Make(ctx, normalizeRecoveryCode(code))
		if err != nil {
			return nil, "", err
		}
		plain[i] = code
		hashes[i] = hashed
	}

	encoded, err := json.Marshal(hashes)
	if err != nil {
		return nil, "", err
	}

	return plain, string(encoded), nil
}

func randomRecoveryCode() (string, error) {
	const chars = 10
	maxIdx := big.NewInt(int64(len(recoveryCodeAlphabet)))
	out := make([]byte, chars)
	for i := range chars {
		n, err := rand.Int(rand.Reader, maxIdx)
		if err != nil {
			return "", err
		}
		out[i] = recoveryCodeAlphabet[n.Int64()]
	}

	return string(out[:5]) + "-" + string(out[5:]), nil
}

func normalizeRecoveryCode(code string) string {
	clean := strings.TrimSpace(strings.ToUpper(code))
	clean = strings.ReplaceAll(clean, "-", "")
	clean = strings.ReplaceAll(clean, " ", "")
	return clean
}
