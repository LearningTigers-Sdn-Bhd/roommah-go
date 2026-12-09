package aiassistant

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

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
	if err != nil || plain == "" {
		return "sk-…"
	}
	if len(plain) <= 4 {
		return "sk-…" + plain
	}
	return "sk-…" + plain[len(plain)-4:]
}

func SaveKey(ctx context.Context, actor *models.User, prop *models.Property, rawKey string) (*models.AIKeyStatus, error) {
	key := strings.TrimSpace(rawKey)
	if !strings.HasPrefix(key, "sk-") {
		return nil, ErrInvalidKeyPrefix
	}
	encrypted, err := crypt.EncryptString(ctx, key)
	if err != nil {
		return nil, err
	}

	if err := db.Transaction(ctx, func(ctx context.Context) error {
		setting, err := core.EnsurePropertySettings(ctx, prop.ID)
		if err != nil {
			return err
		}
		setting.AIOpenAIKeyEncrypted = &encrypted
		setting.AIKeyStatus = nil
		setting.AIKeyCheckedAt = nil
		if err := model.Save(ctx, &setting); err != nil {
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
	setting.AIKeyStatus = &status
	setting.AIKeyCheckedAt = &now
	if err := model.Save(ctx, &setting); err != nil {
		return nil, err
	}
	return &status, nil
}

func RemoveKey(ctx context.Context, actor *models.User, prop *models.Property) (bool, error) {
	var removed bool
	err := db.Transaction(ctx, func(ctx context.Context) error {
		setting, err := core.EnsurePropertySettings(ctx, prop.ID)
		if err != nil || !HasKey(&setting) {
			return err
		}
		setting.AIOpenAIKeyEncrypted = nil
		setting.AIKeyStatus = nil
		setting.AIKeyCheckedAt = nil
		if err := model.Save(ctx, &setting); err != nil {
			return err
		}
		removed = true
		return core.LogActivity(ctx, &prop.ID, actor, "ai-assistant.key-removed", "property", prop.ID, map[string]any{
			"property_id": prop.ID,
		})
	})
	return removed, err
}

func MarkKeyFailing(ctx context.Context, prop *models.Property) (bool, error) {
	if _, err := core.EnsurePropertySettings(ctx, prop.ID); err != nil {
		return false, err
	}
	res, err := db.Exec(ctx, `
		update property_settings
		set ai_key_status = ?, ai_key_checked_at = ?, updated_at = ?
		where property_id = ? and (ai_key_status is null or ai_key_status <> ?)
	`, string(models.AIKeyFailing), date.Now(ctx), date.Now(ctx), prop.ID, string(models.AIKeyFailing))
	if err != nil {
		return false, err
	}
	affected, err := res.RowsAffected()
	if err != nil || affected != 1 {
		return false, err
	}

	return true, notifyKeyFailing(ctx, prop)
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
