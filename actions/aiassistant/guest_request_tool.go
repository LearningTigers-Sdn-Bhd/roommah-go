package aiassistant

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"

	"go.laravel.com/db"

	"app/actions/guestrequests"
	"app/models"
)

type GuestRequestDraft struct {
	Type    models.GuestRequestType `json:"type"`
	Details string                  `json:"details"`
}

var guestRequestTool = function(models.AIToolMakeGuestRequest,
	"Prepare a housekeeping, maintenance, or complaint request. If the result says confirmation is required, repeat the draft and ask the guest to confirm. Report success only if the result has a request_id.",
	`{"type":"object","properties":{"type":{"type":"string","enum":["housekeeping","maintenance","complaint"]},"details":{"type":"string"}},"required":["type","details"],"additionalProperties":false}`)

func (a *agentTurn) makeGuestRequest(ctx context.Context, raw string) (any, error) {
	var draft GuestRequestDraft
	if err := json.Unmarshal([]byte(raw), &draft); err != nil {
		return nil, errToolArguments
	}
	draft.Details = strings.TrimSpace(draft.Details)
	if draft.Type != models.GuestRequestHousekeeping && draft.Type != models.GuestRequestMaintenance && draft.Type != models.GuestRequestComplaint {
		return nil, errToolArguments
	}
	if draft.Details == "" || utf8.RuneCountInString(draft.Details) > 1000 {
		return nil, toolRefusal(guestrequests.ErrDetails.Error())
	}
	if confirmed := a.input.ConfirmedRequest; confirmed == nil || *confirmed != draft {
		a.draft = &draft
		return map[string]any{"confirmation_required": true, "draft": draft}, nil
	}
	a.input.ConfirmedRequest = nil
	request, err := db.TransactionValue(ctx, func(ctx context.Context) (models.GuestRequest, error) {
		thread, err := lockActiveThread(ctx, a.thread)
		if err != nil {
			return models.GuestRequest{}, err
		}
		return guestrequests.OpenFromAssistant(ctx, a.property, *thread.StayID, draft.Type, draft.Details)
	})
	if errors.Is(err, guestrequests.ErrStayStatus) || errors.Is(err, guestrequests.ErrOpenRequestLimit) {
		return nil, toolRefusal(err.Error())
	}
	if err == nil {
		a.guestRequestID = &request.ID
	}
	return map[string]any{"request_id": request.ID}, err
}
