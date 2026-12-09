package core

import "app/models"

func webhookSample(kind models.WebhookEvent) map[string]any {
	guest := map[string]any{"id": 101, "name": "Sample Guest", "email": "guest@example.com", "phone": "+60123456789", "country_code": "MY"}
	switch kind {
	case models.WebhookBookingCreated, models.WebhookBookingUpdated, models.WebhookBookingCancelled, models.WebhookBookingNoShow,
		models.WebhookStayCheckedIn, models.WebhookStayCheckedOut, models.WebhookStayWelcomeReady:
		return bookingWebhookSample(kind, guest)
	case models.WebhookGuestCreated, models.WebhookGuestUpdated:
		return map[string]any{"guest": guest}
	case models.WebhookGuestMerged:
		return map[string]any{"guest": guest, "removed_guest_id": 102}
	case models.WebhookGuestAnonymized:
		return map[string]any{"guest": map[string]any{"id": 101}}
	case models.WebhookPaymentReceived, models.WebhookPaymentRefunded:
		payment := map[string]any{
			"id": 401, "folio_id": 301, "folio_number": "SAMPLE-FOLIO", "stay_id": 201, "amount": "150.00",
			"currency": "MYR", "method": "cash", "purpose": "advance", "status": "completed", "reference": "SAMPLE",
			"receipt_number": "SAMPLE-RECEIPT", "received_on": "2026-12-01", "received_at": "2026-12-01T10:00:00+08:00",
			"refund_number": nil, "refund_of_id": nil, "refund_reason": nil,
		}
		if kind == models.WebhookPaymentRefunded {
			payment["id"], payment["refund_of_id"], payment["refund_number"] = 402, 401, "SAMPLE-REFUND"
			payment["receipt_number"], payment["refund_reason"] = nil, "Sample refund"
		}
		return map[string]any{"payment": payment, "booking": bookingWebhookSample(models.WebhookBookingCreated, guest)["booking"]}
	case models.WebhookFolioClosed:
		return map[string]any{
			"folio": map[string]any{
				"id": 301, "stay_id": 201, "master_group_id": nil, "third_party_group_id": nil,
				"number": "SAMPLE-FOLIO", "invoice_number": "SAMPLE-INVOICE", "status": "closed",
				"balance": "0.00", "currency": "MYR", "closed_at": "2026-12-01T10:00:00+08:00",
			},
			"booking": bookingWebhookSample(models.WebhookBookingCreated, guest)["booking"],
		}
	case models.WebhookRoomCleaned, models.WebhookRoomMaintenanceFlagged:
		return map[string]any{"room": map[string]any{"id": 501, "name": "Unit 101", "unit_type_id": 601, "housekeeping_status": "clean", "needs_maintenance": kind == models.WebhookRoomMaintenanceFlagged, "remark": nil}}
	case models.WebhookNightAuditCompleted:
		return map[string]any{"night_audit": map[string]any{"id": 701, "business_date": "2026-12-01", "status": "completed", "trigger": "manual", "forced": false}}
	case models.WebhookChannelAlert:
		return map[string]any{"alert": map[string]any{"id": 801, "event": "booking_unmapped_room", "label": "Unmapped room", "external_booking_id": "SAMPLE", "revision_id": "SAMPLE-1", "created_at": "2026-12-01T10:00:00+08:00"}}
	case models.WebhookAIEscalated:
		return map[string]any{"thread": map[string]any{"id": "0193b6f2-5c1e-7d3a-9a1f-4c2b8e7d6a10", "place": "lobby", "status": "escalated", "reservation_id": nil, "escalated_at": "2026-12-01T10:00:00+08:00"}, "summary": "The sample guest asked about a late arrival."}
	default:
		return nil
	}
}

func bookingWebhookSample(kind models.WebhookEvent, guest map[string]any) map[string]any {
	status := "confirmed"
	switch kind {
	case models.WebhookBookingCancelled:
		status = "cancelled"
	case models.WebhookBookingNoShow:
		status = "no_show"
	case models.WebhookStayCheckedIn, models.WebhookStayWelcomeReady:
		status = "checked_in"
	case models.WebhookStayCheckedOut:
		status = "checked_out"
	}

	unit := map[string]any{
		"id": 201, "arrival_date": "2026-12-01", "departure_date": "2026-12-02",
		"adults": 2, "children": 0, "unit_type_id": 601, "rate_plan_id": 602, "unit_id": 501,
		"status": status, "guests": []map[string]any{guest}, "bed_id": nil,
		"checked_in_at": nil, "checked_out_at": nil, "day_use_start": nil, "day_use_end": nil,
	}
	data := map[string]any{"booking": map[string]any{
		"id": 201, "reference": "SAMPLE-201", "short_code": "SAMPLE", "status": status,
		"source": nil, "external_reference": nil, "group": nil, "company_id": nil, "booker": guest,
		"currency": "MYR", "total": "150.00", "balance": "0.00", "created_at": "2026-12-01T10:00:00+08:00",
		"units": []map[string]any{unit},
	}}
	switch kind {
	case models.WebhookStayCheckedIn, models.WebhookStayCheckedOut:
		data["unit_id"] = 201
	case models.WebhookStayWelcomeReady:
		data["unit_id"] = 201
		data["stay"] = map[string]any{"url": "https://example.com/stay", "room": "Unit 101", "guest": guest, "pin": "000000"}
	}
	return data
}
