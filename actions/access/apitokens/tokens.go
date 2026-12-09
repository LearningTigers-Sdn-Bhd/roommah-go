package apitokens

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

const apiTokenPrefix = "rmh_live_"

func Issue(ctx context.Context, propertyID int64, actor *models.User, name string, ability models.APIAbility) (string, error) {
	var secret [32]byte
	rand.Read(secret[:])
	plain := apiTokenPrefix + base64.RawURLEncoding.EncodeToString(secret[:])
	row := models.APIToken{PropertyID: propertyID, Name: name, Ability: ability, TokenDigest: apiTokenDigest(plain)}
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &row); err != nil {
			return fmt.Errorf("issue API token: %w", err)
		}
		return core.LogActivity(ctx, &propertyID, actor, "api_token.created", "api_token", row.ID, nil)
	})
	if err != nil {
		return "", err
	}
	return plain, nil
}

func Revoke(ctx context.Context, propertyID int64, actor *models.User, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		row, err := model.Query[models.APIToken]().WhereEq("property_id", propertyID).WhereEq("id", id).LockForUpdate().First(ctx)
		if err != nil || row.RevokedAt != nil {
			return err
		}
		row.RevokedAt = new(date.Now(ctx))
		if err := model.Save(ctx, &row); err != nil {
			return fmt.Errorf("revoke API token: %w", err)
		}
		return core.LogActivity(ctx, &propertyID, actor, "api_token.revoked", "api_token", row.ID, nil)
	})
}

func Authenticate(ctx context.Context, plain, propertyCode string) (models.APIToken, error) {
	if len(plain) != len(apiTokenPrefix)+base64.RawURLEncoding.EncodedLen(32) || !strings.HasPrefix(plain, apiTokenPrefix) {
		return models.APIToken{}, nil
	}
	return db.SelectOne[models.APIToken](ctx, `
		select t.id, t.property_id, t.name, t.ability, t.expires_at, t.created_at
		from api_tokens t join properties p on p.id = t.property_id
		where t.token_digest = ? and t.revoked_at is null and (t.expires_at is null or t.expires_at > ?)
			and p.status <> ? and (? = '' or p.code = ?)
	`, apiTokenDigest(plain), date.Now(ctx), models.PropertySuspended, propertyCode, propertyCode)
}

func apiTokenDigest(plain string) string {
	digest := sha256.Sum256([]byte(plain))
	return hex.EncodeToString(digest[:])
}
