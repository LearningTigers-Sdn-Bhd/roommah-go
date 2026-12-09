package keyportpairings

import (
	"errors"
	"strings"

	"go.laravel.com/web"

	"app/actions/doorlocks"
	"app/guards"
	"app/models"
)

type PairBody struct {
	PairingCode  string  `json:"pairing_code"`
	DeviceName   string  `json:"device_name"`
	Platform     *string `json:"platform"`
	AgentVersion *string `json:"agent_version"`
}

func Store(r *web.Request) *web.Response {
	body, err := r.Bind[PairBody]()
	if err != nil || !validPairBody(body) {
		return guards.KeyportErrorResponse(models.KeyportErrInvalidRequest)
	}
	res, err := doorlocks.PairKeyportDevice(r, body.PairingCode, body.DeviceName, body.Platform, body.AgentVersion)
	if err != nil {
		if apiErr, ok := errors.AsType[doorlocks.KeyportAPIErrorValue](err); ok {
			return guards.KeyportErrorResponse(apiErr.Code)
		}
		return web.Fail(err)
	}
	return web.JSON(res).WithHeader("Cache-Control", "no-store")
}

func validPairBody(b PairBody) bool {
	code := strings.TrimSpace(b.PairingCode)
	name := strings.TrimSpace(b.DeviceName)
	if code == "" || len(code) > 20 || name == "" || len(name) > 80 {
		return false
	}
	if b.Platform != nil && len(*b.Platform) > 40 {
		return false
	}
	if b.AgentVersion != nil && len(*b.AgentVersion) > 40 {
		return false
	}
	return true
}
