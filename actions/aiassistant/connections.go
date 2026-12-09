package aiassistant

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/access/apitokens"
	"app/actions/core"
	"app/models"
)

var ErrConnectionNotFound = errors.New("AI connection not found.")

type ConnectionSummary struct {
	ID        int64
	Name      string
	RevokedAt *time.Time
}

func (c ConnectionSummary) StatusBadge() models.Badge {
	if c.RevokedAt != nil {
		return models.Badge{Value: "revoked", Label: "Revoked", Tone: models.ToneNeutral}
	}
	return models.Badge{Value: "active", Label: "Active", Tone: models.ToneSuccess}
}

func ListConnections(ctx context.Context, propertyID int64) ([]ConnectionSummary, error) {
	return db.Select[ConnectionSummary](ctx, `
		select c.id, t.name, t.revoked_at
		from ai_connections c
		join api_tokens t on t.property_id = c.property_id and t.id = c.api_token_id
		where c.property_id = ?
		order by c.id desc
	`, propertyID)
}

func CountActiveConnections(ctx context.Context, propertyID int64) (int64, error) {
	return db.SelectOne[int64](ctx, `
		select count(*)
		from ai_connections c
		join api_tokens t on t.property_id = c.property_id and t.id = c.api_token_id
		where c.property_id = ? and t.revoked_at is null and (t.expires_at is null or t.expires_at > ?)
	`, propertyID, date.Now(ctx))
}

func CreateConnection(ctx context.Context, actor *models.User, prop *models.Property, name string) (models.AIConnection, string, error) {
	var plain string
	conn, err := db.TransactionValue(ctx, func(ctx context.Context) (models.AIConnection, error) {
		token, secret, err := apitokens.IssueTx(ctx, prop.ID, actor, strings.TrimSpace(name), models.APIAbilityAIChat)
		if err != nil {
			return models.AIConnection{}, err
		}
		row := models.AIConnection{PropertyID: prop.ID, APITokenID: token.ID}
		if err := model.Create(ctx, &row); err != nil {
			return models.AIConnection{}, err
		}
		plain = secret
		err = core.LogActivity(ctx, &prop.ID, actor, "api-access.token-created", "ai_connection", row.ID, map[string]any{
			"name": token.Name, "api_token_id": token.ID,
		})
		return row, err
	})
	if err != nil {
		return models.AIConnection{}, "", err
	}
	return conn, plain, nil
}

func RevokeConnection(ctx context.Context, actor *models.User, prop *models.Property, connectionID int64) (bool, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (bool, error) {
		row, err := model.Query[models.AIConnection]().
			WhereEq("property_id", prop.ID).
			WhereEq("id", connectionID).
			First(ctx)
		if db.IsNotFound(err) {
			return false, ErrConnectionNotFound
		}
		if err != nil {
			return false, err
		}
		revoked, err := apitokens.RevokeTx(ctx, prop.ID, actor, row.APITokenID)
		if err != nil || !revoked {
			return false, err
		}
		err = core.LogActivity(ctx, &prop.ID, actor, "api-access.token-revoked", "ai_connection", row.ID, map[string]any{
			"api_token_id": row.APITokenID,
		})
		return err == nil, err
	})
}
