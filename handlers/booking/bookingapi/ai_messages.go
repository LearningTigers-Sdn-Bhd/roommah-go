package bookingapi

import (
	"fmt"
	"strings"
	"time"

	"go.laravel.com/web"

	"app/actions/aiassistant"
	"app/guards"
	"app/handlers/guests/guestaimessages"
	"app/models"
)

func AIHistory(r *web.Request) *web.Response {
	s := scope(r)
	return guestaimessages.History(r, &s.Property, bookingChatAccess(s))
}

func AIMessage(r *web.Request) *web.Response {
	s := scope(r)
	base := fmt.Sprintf("ai-booking:%d:%s", s.Property.ID, guestIP(r, s.ClientID))
	return guestaimessages.Answer(r, &s.Property, bookingChatAccess(s), aiassistant.ConciergeQuoteIssuer(&s.Property),
		func(threadID string) *web.Response {
			if strings.TrimSpace(threadID) == "" {
				return guards.LimitAIChat(r, base, 20, time.Minute)
			}
			return guards.LimitAIChat(r, base+":"+threadID, 20, time.Minute)
		})
}

func bookingChatAccess(s bookingAccess) aiassistant.ThreadAccess {
	return aiassistant.ThreadAccess{Place: models.AIPlaceBookingEngine, BookingClientID: s.ClientID}
}
