package access

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"math/big"
	"net/http"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/cookie"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const (
	TrustedDeviceCookie   = "roommah_device"
	TrustedDeviceDays     = 90
	TrustedDeviceLifetime = TrustedDeviceDays * 24 * time.Hour

	deviceTokenLength   = 40
	deviceTokenAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
)

var deviceTokenPattern = regexp.MustCompile(`^[A-Za-z0-9]{40}$`)

func RequiresNewDeviceCheck(ctx context.Context, user *models.User) bool {
	if string(config.From(ctx).App.Env) == "demo" {
		return false
	}

	return !user.IsAdmin && user.EmailDeviceCheck && !user.HasConfirmedTwoFactor()
}

func TrustedDeviceToken(r *web.Request) string {
	c, err := r.Cookie(TrustedDeviceCookie)
	if err != nil || !deviceTokenPattern.MatchString(c.Value) {
		return ""
	}

	return c.Value
}

func HashDeviceToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func FindTrustedDevice(r *web.Request, user *models.User) (*models.UserTrustedDevice, error) {
	token := TrustedDeviceToken(r)
	if token == "" {
		return nil, nil
	}

	device, err := model.Query[models.UserTrustedDevice]().
		WhereEq("user_id", user.ID).
		WhereEq("token_hash", HashDeviceToken(token)).
		Where("expires_at", ">", date.Now(r)).
		First(r)
	if err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return &device, nil
}

func TrustDevice(r *web.Request, user *models.User, existing *models.UserTrustedDevice) (*http.Cookie, error) {
	token := TrustedDeviceToken(r)
	if token == "" {
		var err error
		token, err = GenerateDeviceToken()
		if err != nil {
			return nil, err
		}
	}

	now := date.Now(r)
	expiresAt := now.Add(TrustedDeviceLifetime)
	var deviceName *string
	if label := DescribeDevice(r.UserAgent()); label != "" {
		deviceName = &label
	}

	if existing != nil {
		_, err := db.Exec(r, `
			update user_trusted_devices
			set device_name = ?, last_used_at = ?, expires_at = ?, updated_at = ?
			where id = ?
		`, deviceName, now, expiresAt, now, existing.ID)
		if err != nil {
			return nil, err
		}
	} else {
		_, err := db.Exec(r, `
			insert into user_trusted_devices (user_id, token_hash, device_name, last_used_at, expires_at, created_at, updated_at)
			values (?, ?, ?, ?, ?, ?, ?)
			on conflict (user_id, token_hash)
			do update set device_name = excluded.device_name,
				last_used_at = excluded.last_used_at,
				expires_at = excluded.expires_at,
				updated_at = excluded.updated_at
		`, user.ID, HashDeviceToken(token), deviceName, now, expiresAt, now, now)
		if err != nil {
			return nil, err
		}
	}

	return BuildTrustedDeviceCookie(token), nil
}

func BuildTrustedDeviceCookie(token string) *http.Cookie {
	c := cookie.New(TrustedDeviceCookie, token, TrustedDeviceLifetime)
	c.Path = "/"
	c.HttpOnly = true
	c.Secure = true
	c.SameSite = http.SameSiteLaxMode
	return c
}

func GenerateDeviceToken() (string, error) {
	maxIdx := big.NewInt(int64(len(deviceTokenAlphabet)))
	out := make([]byte, deviceTokenLength)
	for i := range deviceTokenLength {
		n, err := rand.Int(rand.Reader, maxIdx)
		if err != nil {
			return "", err
		}
		out[i] = deviceTokenAlphabet[n.Int64()]
	}

	return string(out), nil
}

func isNotFound(err error) bool {
	var notFound *db.NotFoundError
	return errors.As(err, &notFound)
}

type TrustedDeviceItem struct {
	ID         int64     `json:"id"`
	DeviceName string    `json:"deviceName"`
	LastUsedAt time.Time `json:"lastUsedAt"`
	ExpiresAt  time.Time `json:"expiresAt"`
	Current    bool      `json:"current"`
}

func ListTrustedDevices(r *web.Request, user *models.User) ([]TrustedDeviceItem, error) {
	rows, err := model.Query[models.UserTrustedDevice]().
		WhereEq("user_id", user.ID).
		Where("expires_at", ">", date.Now(r)).
		OrderByDesc("last_used_at").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return nil, err
	}
	currentHash := ""
	if token := TrustedDeviceToken(r); token != "" {
		currentHash = HashDeviceToken(token)
	}
	items := make([]TrustedDeviceItem, 0, len(rows))
	for _, row := range rows {
		name := "Unknown device"
		if row.DeviceName != nil && strings.TrimSpace(*row.DeviceName) != "" {
			name = strings.TrimSpace(*row.DeviceName)
		}
		items = append(items, TrustedDeviceItem{
			ID:         row.ID,
			DeviceName: name,
			LastUsedAt: row.LastUsedAt,
			ExpiresAt:  row.ExpiresAt,
			Current:    currentHash != "" && row.TokenHash == currentHash,
		})
	}
	return items, nil
}

func ForgetTrustedDevice(ctx context.Context, userID, deviceID int64) error {
	res, err := db.Exec(ctx, "delete from user_trusted_devices where id = ? and user_id = ?", deviceID, userID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func ClearTrustedDeviceCookie() *http.Cookie {
	c := cookie.New(TrustedDeviceCookie, "", -time.Hour)
	c.Path = "/"
	c.HttpOnly = true
	c.Secure = true
	c.SameSite = http.SameSiteLaxMode
	c.MaxAge = -1
	return c
}
