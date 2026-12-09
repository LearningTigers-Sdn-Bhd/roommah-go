package keyportjobclaims

import (
	"encoding/json"
	"io"
	"strings"
	"time"

	"go.laravel.com/web"

	"app/actions/doorlocks"
	"app/guards"
	"app/models"
	"app/services"
)

type ClaimBody struct {
	AgentVersion      *string                        `json:"agent_version"`
	Simulator         bool                           `json:"simulator"`
	Readers           []doorlocks.KeyportReaderInput `json:"readers"`
	ClientCodePresent bool                           `json:"client_code_present"`
	Busy              bool                           `json:"busy"`
	LongPoll          *bool                          `json:"long_poll"`
}

func Store(r *web.Request) *web.Response {
	body, ok := decodeClaimBody(r)
	if !ok {
		return guards.KeyportErrorResponse(models.KeyportErrInvalidRequest)
	}
	device := guards.CurrentKeyportDevice(r)
	if err := doorlocks.RecordKeyportHeartbeat(r, device, doorlocks.KeyportHeartbeatInput{
		AgentVersion:      body.AgentVersion,
		Simulator:         body.Simulator,
		Readers:           body.Readers,
		ClientCodePresent: body.ClientCodePresent,
	}); err != nil {
		return web.Fail(err)
	}
	if err := doorlocks.SweepKeyportJobs(r, device.PropertyID); err != nil {
		return web.Fail(err)
	}
	if body.Busy {
		return web.NoContent()
	}

	waitSeconds := 0
	if (body.LongPoll == nil || *body.LongPoll) && r.Header.Get("Idempotency-Key") == "" {
		waitSeconds = services.From(r).KeyportPollSeconds
	}
	return claimWithOptionalPoll(r, device, waitSeconds)
}

func claimWithOptionalPoll(r *web.Request, device *models.KeyportDevice, waitSeconds int) *web.Response {
	deadline := time.Now().Add(time.Duration(waitSeconds) * time.Second)
	for {
		job, err := doorlocks.ClaimKeyportJob(r, device)
		if err != nil {
			return web.Fail(err)
		}
		if job != nil {
			return web.JSON(doorlocks.FormatKeyportJobWire(r, device.PropertyID, *job))
		}
		if waitSeconds <= 0 || !time.Now().Before(deadline) {
			return web.NoContent()
		}
		select {
		case <-r.Context().Done():
			return web.NoContent()
		case <-time.After(time.Second):
		}
	}
}

func decodeClaimBody(r *web.Request) (ClaimBody, bool) {
	var body ClaimBody
	if r.Body == nil {
		return body, true
	}
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		return body, false
	}
	if len(strings.TrimSpace(string(raw))) == 0 {
		return body, true
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		return body, false
	}
	if body.AgentVersion != nil && len(*body.AgentVersion) > 40 {
		return body, false
	}
	if len(body.Readers) > 10 {
		return body, false
	}
	for _, rd := range body.Readers {
		if strings.TrimSpace(rd.Kind) == "" || len(rd.Kind) > 20 || strings.TrimSpace(rd.State) == "" || len(rd.State) > 20 {
			return body, false
		}
	}
	return body, true
}
