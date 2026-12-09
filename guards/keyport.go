package guards

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions/doorlocks"
	"app/models"
)

type keyportDeviceContextKey struct{}
type keyportPropertyContextKey struct{}

const minKeyportProtocolVersion = 1

type EnsureKeyportVersion struct{}

func (EnsureKeyportVersion) Handle(r *web.Request, next web.Next) *web.Response {
	v, err := strconv.Atoi(strings.TrimSpace(r.Header.Get("X-Keyport-Version")))
	if err != nil || v < minKeyportProtocolVersion {
		return KeyportErrorResponse(models.KeyportErrUpgradeRequired)
	}
	return next(r)
}

type RequireKeyportDevice struct{}

func (RequireKeyportDevice) Handle(r *web.Request, next web.Next) *web.Response {
	token := CurrentAPIToken(r)
	if token == nil {
		return KeyportErrorResponse(models.KeyportErrUnauthorized)
	}
	device, err := doorlocks.FindActiveKeyportDeviceByToken(r, token.PropertyID, token.ID)
	if db.IsNotFound(err) {
		return KeyportErrorResponse(models.KeyportErrUnauthorized)
	}
	if err != nil {
		return web.Fail(err)
	}
	prop, err := model.Find[models.Property](r, device.PropertyID)
	if db.IsNotFound(err) {
		return KeyportErrorResponse(models.KeyportErrUnauthorized)
	}
	if err != nil {
		return web.Fail(err)
	}
	allowed, err := doorlocks.AllowsProvider(r, &prop, models.LockProviderELock)
	if err != nil {
		return web.Fail(err)
	}
	if !allowed {
		return KeyportErrorResponse(models.KeyportErrDoorLocksDisabled)
	}
	ctx := context.WithValue(r, keyportDeviceContextKey{}, &device)
	ctx = context.WithValue(ctx, keyportPropertyContextKey{}, &prop)
	return next(r.WithContext(ctx)).WithHeader("Cache-Control", "no-store")
}

func CurrentKeyportDevice(ctx context.Context) *models.KeyportDevice {
	device, _ := ctx.Value(keyportDeviceContextKey{}).(*models.KeyportDevice)
	return device
}

func CurrentKeyportProperty(ctx context.Context) *models.Property {
	prop, _ := ctx.Value(keyportPropertyContextKey{}).(*models.Property)
	return prop
}

type RequireDoorLockProvider struct {
	Provider models.LockProvider
}

func (m RequireDoorLockProvider) Handle(r *web.Request, next web.Next) *web.Response {
	prop := CurrentProperty(r)
	if prop == nil {
		return web.Abort(http.StatusNotFound)
	}
	allowed, err := doorlocks.AllowsProvider(r, prop, m.Provider)
	if err != nil {
		return web.Fail(err)
	}
	if !allowed {
		return web.Abort(http.StatusNotFound)
	}
	return next(r)
}

func KeyportErrorResponse(code models.KeyportAPIError, customMessage ...string) *web.Response {
	msg := code.Message()
	if len(customMessage) > 0 && strings.TrimSpace(customMessage[0]) != "" {
		msg = customMessage[0]
	}
	return web.JSON(map[string]any{
		"error": map[string]string{"code": string(code), "message": msg},
	}).WithStatus(code.Status()).WithHeader("Cache-Control", "no-store")
}
