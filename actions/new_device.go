package actions

import (
	"context"
	"crypto/rand"
	"fmt"
	"math"
	"math/big"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/web"

	"app/models"
)

const (
	NewDeviceCodeValidMinutes  = 15
	NewDeviceCodeResendSeconds = 60
	NewDeviceCodeMaxAttempts   = 5
	NewDeviceCodesPerHour      = 5
)

func SecondsUntilNewDeviceResend(ctx context.Context, user *models.User) (int, error) {
	otp, err := model.Query[models.EmailOTP]().
		WhereEq("user_id", user.ID).
		First(ctx)
	if err != nil {
		if isNotFound(err) {
			return 0, nil
		}
		return 0, err
	}

	readyAt := otp.CreatedAt.Add(NewDeviceCodeResendSeconds * time.Second)
	remaining := readyAt.Sub(date.Now(ctx)).Seconds()
	if remaining <= 0 {
		return 0, nil
	}

	return int(math.Ceil(remaining)), nil
}

func SendNewDeviceCode(r *web.Request, user *models.User) (bool, error) {
	wait, err := SecondsUntilNewDeviceResend(r, user)
	if err != nil {
		return false, err
	}
	if wait > 0 {
		return false, nil
	}
	// Each new code resets the 5-try limit, so cap codes per hour or the limit means little.
	if _, err := rate.Attempt(r, fmt.Sprintf("device-code:%d", user.ID), rate.PerHour(NewDeviceCodesPerHour)); err != nil {
		return false, err
	}

	code, err := generateSixDigitCode()
	if err != nil {
		return false, err
	}

	codeHash, err := hash.Make(r, code)
	if err != nil {
		return false, err
	}

	now := date.Now(r)
	expiresAt := now.Add(NewDeviceCodeValidMinutes * time.Minute)
	_, err = db.Exec(r, `
		insert into email_otps (user_id, code_hash, attempts, expires_at, created_at)
		values (?, ?, 0, ?, ?)
		on conflict (user_id)
		do update set code_hash = excluded.code_hash,
			attempts = 0,
			expires_at = excluded.expires_at,
			created_at = excluded.created_at
	`, user.ID, codeHash, expiresAt, now)
	if err != nil {
		return false, err
	}

	mailable := NewDeviceCodeMail{
		UserName:     user.Name,
		Code:         code,
		Device:       DescribeDevice(r.UserAgent()),
		IPAddress:    r.IP(),
		ValidMinutes: NewDeviceCodeValidMinutes,
	}
	if err := mail.To(user).Send(r, mailable); err != nil {
		return false, err
	}

	return true, nil
}

func ConfirmNewDeviceSignIn(r *web.Request, user *models.User, rawCode string, remember bool) (*http.Cookie, bool, error) {
	if !user.IsActive() {
		return nil, false, nil
	}

	pending, err := model.Query[models.EmailOTP]().
		WhereEq("user_id", user.ID).
		First(r)
	if err != nil {
		if isNotFound(err) {
			return nil, false, nil
		}
		return nil, false, err
	}

	now := date.Now(r)
	res, err := db.Exec(r, `
		update email_otps
		set attempts = attempts + 1
		where id = ? and attempts < ? and expires_at > ?
	`, pending.ID, NewDeviceCodeMaxAttempts, now)
	if err != nil {
		return nil, false, err
	}

	claimed, _ := res.RowsAffected()
	clean := strings.TrimSpace(rawCode)
	if claimed == 0 || !hash.Check(clean, pending.CodeHash) {
		return nil, false, nil
	}

	if _, err := db.Exec(r, "delete from email_otps where id = ?", pending.ID); err != nil {
		return nil, false, err
	}

	if err := auth.Login(r, user, remember); err != nil {
		return nil, false, err
	}

	deviceCookie, err := TrustDevice(r, user, nil)
	if err != nil {
		return nil, false, err
	}

	return deviceCookie, true, nil
}

func MaskEmail(email string) string {
	name, domain, ok := strings.Cut(email, "@")
	if !ok || name == "" {
		return email
	}

	runes := []rune(name)
	return string(runes[0]) + "***@" + domain
}

func generateSixDigitCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%06d", n.Int64()), nil
}
