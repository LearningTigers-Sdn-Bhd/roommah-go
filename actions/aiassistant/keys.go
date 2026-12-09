package aiassistant

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/actions/core"
	"app/integrations/openai"
	"app/models"
	"app/notifications"
	"app/services"
)

var ErrInvalidKeyPrefix = errors.New("An OpenAI API key starts with sk-.")

func HasKey(setting *models.PropertySetting) bool {
	return setting != nil && setting.AIOpenAIKeyEncrypted != nil && *setting.AIOpenAIKeyEncrypted != ""
}

func MaskKey(ctx context.Context, setting *models.PropertySetting) string {
	if !HasKey(setting) {
		return ""
	}
	plain, err := crypt.DecryptString(ctx, *setting.AIOpenAIKeyEncrypted)
	if err != nil || len(plain) <= len("sk-")+4 {
		return "sk-…"
	}
	return "sk-…" + plain[len(plain)-4:]
}

func SaveKey(ctx context.Context, actor *models.User, prop *models.Property, rawKey string) (*models.AIKeyStatus, error) {
	key := strings.TrimSpace(rawKey)
	if !strings.HasPrefix(key, "sk-") || len(key) == len("sk-") ||
		strings.ContainsAny(key, " \t\r\n") {
		return nil, ErrInvalidKeyPrefix
	}
	encrypted, err := crypt.EncryptString(ctx, key)
	if err != nil {
		return nil, err
	}

	if err := db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := core.EnsurePropertySettings(ctx, prop.ID); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `
			update property_settings
			set ai_openai_key_encrypted = ?, ai_key_status = null, ai_key_checked_at = null, updated_at = ?
			where property_id = ?
		`, encrypted, date.Now(ctx), prop.ID); err != nil {
			return err
		}
		return core.LogActivity(ctx, &prop.ID, actor, "ai-assistant.key-saved", "property", prop.ID, map[string]any{
			"property_id": prop.ID,
		})
	}); err != nil {
		return nil, err
	}

	return TestKey(ctx, prop)
}

func TestKey(ctx context.Context, prop *models.Property) (*models.AIKeyStatus, error) {
	setting, err := core.EnsurePropertySettings(ctx, prop.ID)
	if err != nil || !HasKey(&setting) {
		return nil, err
	}
	plain, err := crypt.DecryptString(ctx, *setting.AIOpenAIKeyEncrypted)
	if err != nil {
		return nil, err
	}

	gateway := services.From(ctx).OpenAI
	if gateway == nil {
		return nil, openai.ErrProviderUnavailable
	}

	status := models.AIKeyWorking
	if err := gateway.CheckKey(ctx, plain); err != nil {
		if !openai.IsKeyRefused(err) {
			return nil, err
		}
		status = models.AIKeyFailing
	}

	now := date.Now(ctx)
	result, err := db.Exec(ctx, `
		update property_settings
		set ai_key_status = ?, ai_key_checked_at = ?, updated_at = ?
		where property_id = ? and ai_openai_key_encrypted = ?
	`, status, now, now, prop.ID, *setting.AIOpenAIKeyEncrypted)
	if err != nil {
		return nil, err
	}
	affected, err := result.RowsAffected()
	if err != nil || affected == 0 {
		return nil, err
	}
	return &status, nil
}

func RemoveKey(ctx context.Context, actor *models.User, prop *models.Property) (bool, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (bool, error) {
		result, err := db.Exec(ctx, `
			update property_settings
			set ai_openai_key_encrypted = null, ai_key_status = null, ai_key_checked_at = null, updated_at = ?
			where property_id = ? and ai_openai_key_encrypted is not null
		`, date.Now(ctx), prop.ID)
		if err != nil {
			return false, err
		}
		affected, err := result.RowsAffected()
		if err != nil || affected == 0 {
			return false, err
		}
		err = core.LogActivity(ctx, &prop.ID, actor, "ai-assistant.key-removed", "property", prop.ID, nil)
		return err == nil, err
	})
}

func MarkKeyFailing(ctx context.Context, prop *models.Property) (bool, error) {
	return markKeyFailing(ctx, prop, nil)
}

func markKeyFailing(ctx context.Context, prop *models.Property, expected *string) (bool, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (bool, error) {
		now := date.Now(ctx)
		result, err := db.Exec(ctx, `
			update property_settings
			set ai_key_status = ?, ai_key_checked_at = ?, updated_at = ?
			where property_id = ? and ai_openai_key_encrypted is not null and ai_key_status is distinct from ?
				and (?::text is null or ai_openai_key_encrypted = ?)
		`, models.AIKeyFailing, now, now, prop.ID, models.AIKeyFailing, expected, expected)
		if err != nil {
			return false, err
		}
		affected, err := result.RowsAffected()
		if err != nil || affected == 0 {
			return false, err
		}
		err = notifyKeyFailing(ctx, prop)
		return err == nil, err
	})
}

func notifyKeyFailing(ctx context.Context, prop *models.Property) error {
	recipients, err := core.ActiveStaffWithPermission(ctx, prop.ID, models.PermSettingsManage, nil)
	if err != nil || len(recipients) == 0 {
		return err
	}
	payload := notifications.StaffEventPayload{
		PropertyName: prop.Name,
		Title:        "AI key stopped working",
		Body:         "OpenAI refused the key. Guests are handed to staff until you test the key again.",
		ActionLabel:  "Open AI assistant settings",
		ActionURL:    "/p/" + prop.Code + "/settings/ai-assistant",
	}
	return core.DispatchStaffNotification(ctx, prop.ID, nil, nil, models.NotifAIKeyFailing, recipients, payload, notifications.AIKeyFailing{
		StaffEventPayload: payload,
	})
}
