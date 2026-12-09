package keyportjobresults

import (
	"encoding/json"
	"errors"
	"io"
	"strings"

	"go.laravel.com/web"

	"app/actions/doorlocks"
	"app/guards"
	"app/models"
)

type ResultCard struct {
	LockNo   *string `json:"lock_no"`
	CheckOut *string `json:"check_out"`
	Flags    *int    `json:"flags"`
}

type ResultBody struct {
	Status       string      `json:"status"`
	Serial       *string     `json:"serial"`
	ErrorCode    *string     `json:"error_code"`
	ErrorMessage *string     `json:"error_message"`
	Card         *ResultCard `json:"card"`
	FinishedAt   *string     `json:"finished_at"`
}

func Store(r *web.Request) *web.Response {
	body, ok := decodeResultBody(r)
	if !ok {
		return guards.KeyportErrorResponse(models.KeyportErrInvalidRequest)
	}
	device := guards.CurrentKeyportDevice(r)
	input := doorlocks.KeyportJobResultInput{
		Status:       models.KeyportJobStatus(body.Status),
		Serial:       body.Serial,
		ErrorCode:    body.ErrorCode,
		ErrorMessage: body.ErrorMessage,
	}
	if body.Card != nil {
		input.CardLockNo = body.Card.LockNo
		input.CardCheckOut = body.Card.CheckOut
		input.CardFlags = body.Card.Flags
	}
	if err := doorlocks.ReportKeyportJobResult(r, device, r.PathValue("job"), input); err != nil {
		if apiErr, ok := errors.AsType[doorlocks.KeyportAPIErrorValue](err); ok {
			return guards.KeyportErrorResponse(apiErr.Code)
		}
		return web.Fail(err)
	}
	return web.NoContent()
}

func decodeResultBody(r *web.Request) (ResultBody, bool) {
	var body ResultBody
	if r.Body == nil {
		return body, false
	}
	raw, err := io.ReadAll(r.Body)
	if err != nil || len(strings.TrimSpace(string(raw))) == 0 {
		return body, false
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		return body, false
	}
	if !models.IsReportableKeyportJobStatus(models.KeyportJobStatus(body.Status)) {
		return body, false
	}
	if !withinLimit(body.Serial, 32) || !withinLimit(body.ErrorCode, 64) ||
		!withinLimit(body.ErrorMessage, 500) || !withinLimit(body.FinishedAt, 40) {
		return body, false
	}
	if body.Card != nil && (!withinLimit(body.Card.LockNo, 32) || !withinLimit(body.Card.CheckOut, 32)) {
		return body, false
	}
	return body, true
}

func withinLimit(s *string, maxLen int) bool {
	return s == nil || len(*s) <= maxLen
}
