package aiassistant

import (
	"context"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type ChatTranscript struct {
	Thread   string             `json:"thread"`
	Messages []models.AIMessage `json:"messages"`
	Cards    []ReplyCard        `json:"cards"`
}

func ChatHistory(ctx context.Context, prop *models.Property, access ThreadAccess, threadID string) (ChatTranscript, error) {
	if err := authorizePlace(ctx, prop, access); err != nil {
		return ChatTranscript{}, err
	}
	if threadID == "" {
		return ChatTranscript{Messages: []models.AIMessage{}}, nil
	}
	thread, err := threadQuery(prop.ID).WhereEq("id", threadID).First(ctx)
	if db.IsNotFound(err) || (err == nil && !canAccessThread(thread, access)) {
		return ChatTranscript{}, ErrThreadUnavailable
	}
	if err != nil {
		return ChatTranscript{}, err
	}
	if thread.Status == models.AIThreadClosed {
		return ChatTranscript{}, ErrThreadClosed
	}
	messages, err := model.Query[models.AIMessage]().WhereEq("property_id", prop.ID).WhereEq("ai_thread_id", thread.ID).
		WhereNe("role", models.AIMessageProvider).OrderByDesc("id").Limit(24).Get(ctx)
	slices.Reverse(messages)
	if err != nil {
		return ChatTranscript{}, err
	}
	out := ChatTranscript{Thread: thread.ID, Messages: messages}
	if thread.Place != models.AIPlaceStaff {
		out.Cards, err = openQuoteCard(ctx, prop, thread)
	}
	return out, err
}

func canAccessThread(thread models.AIThread, access ThreadAccess) bool {
	return thread.Place == access.Place && equalOptionalInt64(thread.StayID, access.StayID) &&
		equalOptionalInt64(thread.UserID, access.UserID) && equalOptionalInt64(thread.AIConnectionID, access.AIConnectionID) &&
		equalOptionalInt64(thread.BookingClientID, access.BookingClientID)
}
