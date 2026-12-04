package actions

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"image/png"
	"net/url"
	"strings"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const (
	TOTPPeriodSeconds = 30
	TOTPSkewSteps     = 1
	TwoFactorIssuer   = "Roommah"
)

var (
	ErrTwoFactorNotPending   = errors.New("two-factor setup is not pending")
	ErrTwoFactorNotConfirmed = errors.New("two-factor authentication is not enabled")
	ErrTwoFactorInvalidCode  = errors.New("invalid two-factor authentication code")
)

type TwoFactorSetup struct {
	SetupKey      string `json:"setupKey"`
	QRCodeDataURL string `json:"qrCodeDataUrl"`
	OTPAuthURL    string `json:"otpAuthUrl"`
}

func BeginTwoFactorSetup(ctx context.Context, user *models.User) (TwoFactorSetup, error) {
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      TwoFactorIssuer,
		AccountName: user.Email,
		Period:      TOTPPeriodSeconds,
		Digits:      otp.DigitsSix,
		Algorithm:   otp.AlgorithmSHA1,
	})
	if err != nil {
		return TwoFactorSetup{}, err
	}

	encrypted, err := crypt.EncryptString(ctx, key.Secret())
	if err != nil {
		return TwoFactorSetup{}, err
	}

	now := date.Now(ctx)
	_, err = db.Exec(ctx, `
		update users
		set two_factor_secret = ?,
			two_factor_recovery_codes = null,
			two_factor_confirmed_at = null,
			two_factor_last_used_step = null,
			updated_at = ?
		where id = ?
	`, encrypted, now, user.ID)
	if err != nil {
		return TwoFactorSetup{}, err
	}

	user.TwoFactorSecret = &encrypted
	user.TwoFactorRecoveryCodes = nil
	user.TwoFactorConfirmedAt = nil
	user.TwoFactorLastUsedStep = nil

	return buildTwoFactorSetup(key)
}

func PendingTwoFactorSetup(ctx context.Context, user *models.User) (*TwoFactorSetup, error) {
	if !user.HasPendingTwoFactor() {
		return nil, nil
	}

	secret, err := crypt.DecryptString(ctx, *user.TwoFactorSecret)
	if err != nil {
		return nil, err
	}

	key, err := buildOTPKey(user.Email, secret)
	if err != nil {
		return nil, err
	}

	setup, err := buildTwoFactorSetup(key)
	if err != nil {
		return nil, err
	}

	return &setup, nil
}

func ConfirmTwoFactorSetup(ctx context.Context, user *models.User, code string) ([]string, error) {
	if !user.HasPendingTwoFactor() {
		return nil, ErrTwoFactorNotPending
	}

	secret, err := crypt.DecryptString(ctx, *user.TwoFactorSecret)
	if err != nil {
		return nil, err
	}

	now := date.Now(ctx)
	step, ok := matchTOTPStep(secret, code, now, user.TwoFactorLastUsedStep)
	if !ok {
		return nil, ErrTwoFactorInvalidCode
	}

	plainCodes, encodedHashes, err := generateAndHashRecoveryCodes(ctx)
	if err != nil {
		return nil, err
	}

	res, err := db.Exec(ctx, `
		update users
		set two_factor_confirmed_at = ?,
			two_factor_last_used_step = ?,
			two_factor_recovery_codes = ?,
			updated_at = ?
		where id = ?
		  and two_factor_secret is not null
		  and two_factor_confirmed_at is null
		  and (two_factor_last_used_step is null or two_factor_last_used_step < ?)
	`, now, step, encodedHashes, now, user.ID, step)
	if err != nil {
		return nil, err
	}
	if rows, _ := res.RowsAffected(); rows == 0 {
		return nil, ErrTwoFactorInvalidCode
	}

	user.TwoFactorConfirmedAt = &now
	user.TwoFactorLastUsedStep = &step
	user.TwoFactorRecoveryCodes = &encodedHashes

	return plainCodes, nil
}

func VerifyTwoFactorCode(ctx context.Context, user *models.User, code string) (bool, error) {
	if !user.HasConfirmedTwoFactor() || !user.IsActive() {
		return false, nil
	}

	fresh, err := model.Find[models.User](ctx, user.ID)
	if err != nil || !fresh.HasConfirmedTwoFactor() || !fresh.IsActive() {
		return false, nil
	}

	secret, err := crypt.DecryptString(ctx, *fresh.TwoFactorSecret)
	if err != nil {
		return false, err
	}

	now := date.Now(ctx)
	step, ok := matchTOTPStep(secret, code, now, fresh.TwoFactorLastUsedStep)
	if !ok {
		return false, nil
	}

	res, err := db.Exec(ctx, `
		update users
		set two_factor_last_used_step = ?, updated_at = ?
		where id = ?
		  and (two_factor_last_used_step is null or two_factor_last_used_step < ?)
	`, step, now, fresh.ID, step)
	if err != nil {
		return false, err
	}

	rows, _ := res.RowsAffected()
	return rows == 1, nil
}

func DisableTwoFactor(ctx context.Context, user *models.User) error {
	now := date.Now(ctx)
	_, err := db.Exec(ctx, `
		update users
		set two_factor_secret = null,
			two_factor_recovery_codes = null,
			two_factor_confirmed_at = null,
			two_factor_last_used_step = null,
			updated_at = ?
		where id = ?
	`, now, user.ID)
	if err != nil {
		return err
	}

	user.TwoFactorSecret = nil
	user.TwoFactorRecoveryCodes = nil
	user.TwoFactorConfirmedAt = nil
	user.TwoFactorLastUsedStep = nil

	return nil
}

func matchTOTPStep(secret, code string, now time.Time, lastUsedStep *int64) (int64, bool) {
	clean := strings.TrimSpace(code)
	if len(clean) != 6 {
		return 0, false
	}

	currentStep := now.Unix() / TOTPPeriodSeconds
	for offset := int64(-TOTPSkewSteps); offset <= TOTPSkewSteps; offset++ {
		step := currentStep + offset
		if step < 0 {
			continue
		}
		stepTime := time.Unix(step*TOTPPeriodSeconds, 0).UTC()
		ok, err := totp.ValidateCustom(clean, secret, stepTime, totp.ValidateOpts{
			Period:    TOTPPeriodSeconds,
			Skew:      0,
			Digits:    otp.DigitsSix,
			Algorithm: otp.AlgorithmSHA1,
		})
		if err == nil && ok {
			if lastUsedStep != nil && step <= *lastUsedStep {
				return 0, false
			}
			return step, true
		}
	}

	return 0, false
}

func buildOTPKey(email, secret string) (*otp.Key, error) {
	q := url.Values{}
	q.Set("secret", secret)
	q.Set("issuer", TwoFactorIssuer)
	q.Set("algorithm", "SHA1")
	q.Set("digits", "6")
	q.Set("period", fmt.Sprintf("%d", TOTPPeriodSeconds))

	label := url.PathEscape(TwoFactorIssuer) + ":" + url.PathEscape(email)
	rawURL := "otpauth://totp/" + label + "?" + q.Encode()
	return otp.NewKeyFromURL(rawURL)
}

func buildTwoFactorSetup(key *otp.Key) (TwoFactorSetup, error) {
	img, err := key.Image(200, 200)
	if err != nil {
		return TwoFactorSetup{}, err
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return TwoFactorSetup{}, err
	}

	return TwoFactorSetup{
		SetupKey:      key.Secret(),
		QRCodeDataURL: "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()),
		OTPAuthURL:    key.URL(),
	}, nil
}
