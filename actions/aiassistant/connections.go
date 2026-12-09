package aiassistant

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

const connectionTokenPrefix = "rm_ai_"

var (
	ErrConnectionNotFound     = errors.New("AI connection not found.")
	ErrConnectionUnauthorized = errors.New("Use an active AI connection token.")
)

func ListConnections(ctx context.Context, propertyID int64) ([]models.AIConnection, error) {
	return model.Query[models.AIConnection]().
		WhereEq("property_id", propertyID).
		OrderByDesc("id").
		Get(ctx)
}

func CountActiveConnections(ctx context.Context, propertyID int64) (int64, error) {
	return db.SelectOne[int64](ctx, "select count(*) from ai_connections where property_id = ? and revoked_at is null", propertyID)
}

func CreateConnection(ctx context.Context, actor *models.User, prop *models.Property, name string) (models.AIConnection, string, error) {
	trimmed := strings.TrimSpace(name)
	plainToken := connectionTokenPrefix + core.RandomHexToken(32)
	digest := connectionDigest(plainToken)

	conn, err := db.TransactionValue(ctx, func(ctx context.Context) (models.AIConnection, error) {
		row := models.AIConnection{
			PropertyID:  prop.ID,
			Name:        trimmed,
			TokenDigest: &digest,
		}
		if err := model.Create(ctx, &row); err != nil {
			return models.AIConnection{}, err
		}
		err := core.LogActivity(ctx, &prop.ID, actor, "api-access.token-created", "ai_connection", row.ID, map[string]any{
			"property_id": prop.ID,
			"name":        row.Name,
		})
		return row, err
	})
	return conn, plainToken, err
}

func RevokeConnection(ctx context.Context, actor *models.User, prop *models.Property, connectionID int64) (bool, error) {
	var revoked bool
	err := db.Transaction(ctx, func(ctx context.Context) error {
		row, err := model.Query[models.AIConnection]().
			WhereEq("property_id", prop.ID).
			WhereEq("id", connectionID).
			First(ctx)
		if db.IsNotFound(err) {
			return ErrConnectionNotFound
		}
		if err != nil || row.RevokedAt != nil {
			return err
		}

		now := date.Now(ctx)
		row.RevokedAt = &now
		row.TokenDigest = nil
		if err := model.Save(ctx, &row); err != nil {
			return err
		}
		revoked = true
		return core.LogActivity(ctx, &prop.ID, actor, "api-access.token-revoked", "ai_connection", row.ID, map[string]any{
			"property_id": prop.ID,
			"name":        row.Name,
		})
	})
	return revoked, err
}

func AuthenticateConnection(ctx context.Context, plainToken string) (models.AIConnection, error) {
	if len(plainToken) != len(connectionTokenPrefix)+64 || !strings.HasPrefix(plainToken, connectionTokenPrefix) {
		return models.AIConnection{}, ErrConnectionUnauthorized
	}
	conn, err := model.Query[models.AIConnection]().
		WhereEq("token_digest", connectionDigest(plainToken)).
		WhereNull("revoked_at").
		First(ctx)
	if db.IsNotFound(err) {
		return models.AIConnection{}, ErrConnectionUnauthorized
	}
	return conn, err
}

func connectionDigest(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
