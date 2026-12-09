package aiassistant

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"fmt"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type APIMessage struct {
	Channel   models.AIChannel
	Reference string
	Text      string
	GuestName string
}

func APIConnectionFor(ctx context.Context, token *models.APIToken) (models.AIConnection, error) {
	return model.Query[models.AIConnection]().WhereEq("property_id", token.PropertyID).
		WhereEq("api_token_id", token.ID).First(ctx)
}

func AnswerAPIMessage(ctx context.Context, prop *models.Property, connection models.AIConnection,
	message APIMessage, issue QuoteIssuer, completed func(context.Context, Reply) error) (Reply, error) {
	thread, err := FindOrStartAPIThread(ctx, prop, connection, message)
	if err != nil {
		return Reply{}, err
	}
	return ReplyInThread(ctx, prop, ReplyInput{
		ThreadID: thread.ID, Text: message.Text, IssueQuote: issue, OnCompleted: completed,
		Access: ThreadAccess{Place: models.AIPlaceAPI, AIConnectionID: &connection.ID},
	})
}

func FindOrStartAPIThread(ctx context.Context, prop *models.Property, connection models.AIConnection, message APIMessage) (models.AIThread, error) {
	if connection.ID == 0 || connection.PropertyID != prop.ID {
		return models.AIThread{}, ErrThreadUnavailable
	}
	hash := externalReferenceHash(ctx, prop.ID, message)
	return db.TransactionValue(ctx, func(ctx context.Context) (models.AIThread, error) {
		if err := authorizePlace(ctx, prop, ThreadAccess{Place: models.AIPlaceAPI}); err != nil {
			return models.AIThread{}, err
		}
		contactID, err := touchAPIContact(ctx, prop.ID, hash, message)
		if err != nil {
			return models.AIThread{}, err
		}
		return findAPIThread(ctx, prop.ID, connection.ID, contactID, hash)
	})
}

// The contact upsert holds the property/reference row lock until thread selection commits.
func findAPIThread(ctx context.Context, propertyID, connectionID, contactID int64, hash string) (models.AIThread, error) {
	now := date.Now(ctx)
	quietSince := now.Add(-24 * time.Hour)
	thread, err := db.SelectOne[models.AIThread](ctx, `
		select * from ai_threads
		where property_id = ? and ai_connection_id = ? and external_ref_hash = ? and place = 'api'
			and status in ('open', 'escalated') and greatest(last_message_at, resolved_at) > ?
		order by last_message_at desc, id desc limit 1
	`, propertyID, connectionID, hash, quietSince)
	if !db.IsNotFound(err) {
		return thread, err
	}
	if _, err := db.Exec(ctx, `
		update ai_threads set status = 'closed'
		where property_id = ? and ai_connection_id = ? and external_ref_hash = ? and place = 'api'
			and status = 'open' and greatest(last_message_at, resolved_at) <= ?
	`, propertyID, connectionID, hash, quietSince); err != nil {
		return models.AIThread{}, err
	}
	thread = models.AIThread{
		PropertyID: propertyID, AIConnectionID: &connectionID, AIContactID: &contactID, ExternalRefHash: &hash,
		Place: models.AIPlaceAPI, Status: models.AIThreadOpen, LastMessageAt: now,
	}
	err = model.Create(ctx, &thread)
	return thread, err
}

func externalReferenceHash(ctx context.Context, propertyID int64, message APIMessage) string {
	mac := hmac.New(sha256.New, []byte(config.From(ctx).App.Key))
	fmt.Fprintf(mac, "ai-contact:%d:%s:%s", propertyID, message.Channel, message.Reference)
	return fmt.Sprintf("%x", mac.Sum(nil))
}

var whatsAppNumber = regexp.MustCompile(`^\+?([0-9]{8,15})(@c\.us|@s\.whatsapp\.net)?$`)

func touchAPIContact(ctx context.Context, propertyID int64, hash string, message APIMessage) (int64, error) {
	var phone *string
	if match := whatsAppNumber.FindStringSubmatch(message.Reference); message.Channel == models.AIChannelWhatsApp && match != nil {
		ciphertext, err := crypt.EncryptString(ctx, "+"+match[1])
		if err != nil {
			return 0, err
		}
		phone = &ciphertext
	}
	now := date.Now(ctx)
	return db.SelectOne[int64](ctx, `
		insert into ai_contacts (property_id, channel, external_ref_hash, name, phone_encrypted, first_seen_at, last_seen_at)
		values (?, ?, ?, nullif(?, ''), ?, ?, ?)
		on conflict (property_id, external_ref_hash) do update
		set name = coalesce(excluded.name, ai_contacts.name), phone_encrypted = coalesce(excluded.phone_encrypted, ai_contacts.phone_encrypted),
			last_seen_at = greatest(ai_contacts.last_seen_at, excluded.last_seen_at)
		returning id
	`, propertyID, message.Channel, hash, strings.TrimSpace(message.GuestName), phone, now, now)
}
