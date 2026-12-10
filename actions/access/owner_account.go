package access

import (
	"context"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/actions/core"
	"app/models"
)

// CreateOwnerAccount creates an owner with a password the admin set. The password is never stored or logged in
// plain text, and the owner must replace it at first sign-in, within the temporary password lifetime.
func CreateOwnerAccount(ctx context.Context, prop *models.Property, actor *models.User, roleID int64, name, email, password string, verified bool) (models.User, error) {
	normalized := strings.ToLower(strings.TrimSpace(email))
	if err := lockStaffEmail(ctx, normalized); err != nil {
		return models.User{}, err
	}
	exists, err := db.SelectOne[bool](ctx, "select exists(select 1 from users where lower(email) = ?)", normalized)
	if err != nil {
		return models.User{}, err
	}
	if exists {
		return models.User{}, ErrEmailAlreadyRegistered
	}
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return models.User{}, err
	}
	now := date.Now(ctx)
	expires := now.Add(staffPasswordLifetime)
	user := models.User{
		PropertyID: &prop.ID, Name: strings.TrimSpace(name), Email: normalized, Password: hashed,
		MustChangePassword: true, TemporaryPasswordExpiresAt: &expires, EmailDeviceCheck: true,
	}
	if verified {
		user.EmailVerifiedAt = &now
	}
	if err := model.Create(ctx, &user); err != nil {
		if db.IsUniqueViolation(err) {
			return models.User{}, ErrEmailAlreadyRegistered
		}
		return models.User{}, err
	}
	if err := model.Create(ctx, &models.PropertyMembership{PropertyID: prop.ID, UserID: user.ID, RoleID: roleID}); err != nil {
		return models.User{}, err
	}
	if err := core.LogActivity(ctx, &prop.ID, actor, "owner.created-with-password", "user", user.ID, map[string]any{"email_verified": verified}); err != nil {
		return models.User{}, err
	}
	return user, nil
}
