package platform

import (
	"context"
	"crypto/rand"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/actions/core"
	"app/actions/ledger"
	"app/models"
)

const TemporaryPasswordLifetime = 14 * 24 * time.Hour

type PropertyOwnerRow struct {
	Property string
	Name     string
	Email    string
}

type TemporaryOwnerPassword struct {
	Code      string
	Name      string
	Email     string
	Password  string `json:"-"`
	ExpiresAt time.Time
	UserID    int64
}

func CreatePartnerPropertyOwners(ctx context.Context, actor *models.User, partnerID int64, rows []PropertyOwnerRow) ([]TemporaryOwnerPassword, error) {
	if actor == nil || (!actor.IsAdmin && (actor.PartnerID == nil || *actor.PartnerID != partnerID)) {
		return nil, &db.NotFoundError{Table: "partners"}
	}
	return db.TransactionValue(ctx, func(ctx context.Context) ([]TemporaryOwnerPassword, error) {
		partner, err := db.SelectOne[models.Partner](ctx, "select * from partners where id=? and status='active' for update", partnerID)
		if err != nil {
			return nil, err
		}
		if !actor.IsAdmin && !partner.CanCreateProperties {
			return nil, ErrPartnerCannotCreate
		}
		result := make([]TemporaryOwnerPassword, 0, len(rows))
		ids := make([]int64, 0, len(rows))
		for i, row := range rows {
			credentials, err := provisionPartnerOwner(ctx, actor, &partner, row)
			if err != nil {
				return nil, fmt.Errorf("row %d: %w", i+1, err)
			}
			result = append(result, credentials)
			ids = append(ids, credentials.UserID)
		}
		err = core.LogActivity(ctx, nil, actor, "partner.temporary-passwords-exported", "partner", partnerID, map[string]any{
			"user_ids": ids, "format": "csv",
		})
		return result, err
	})
}

func provisionPartnerOwner(ctx context.Context, actor *models.User, partner *models.Partner, row PropertyOwnerRow) (TemporaryOwnerPassword, error) {
	exists, err := db.SelectOne[bool](ctx, `
		select exists(select 1 from users where lower(email)=?) or exists(
			select 1 from staff_invitations where email=? and accepted_at is null and revoked_at is null and expires_at>?)
	`, row.Email, row.Email, date.Now(ctx))
	if err != nil {
		return TemporaryOwnerPassword{}, err
	}
	if exists {
		return TemporaryOwnerPassword{}, ErrPartnerEmailInUse
	}
	prop, err := ledger.CreateProperty(ctx, actor, ledger.CreatePropertyInput{Name: row.Property, Prefix: partner.CodePrefix, PartnerID: &partner.ID})
	if err != nil {
		return TemporaryOwnerPassword{}, err
	}
	password := rand.Text() + "-a9"
	expires := date.Now(ctx).Add(TemporaryPasswordLifetime)
	user, err := createTemporaryOwner(ctx, &prop, row, password, expires)
	if err != nil {
		return TemporaryOwnerPassword{}, err
	}
	if err := core.LogActivity(ctx, &prop.ID, actor, "staff.created-with-temp-password", "user", user.ID, nil); err != nil {
		return TemporaryOwnerPassword{}, err
	}
	return TemporaryOwnerPassword{Code: prop.Code, Name: user.Name, Email: user.Email, Password: password, ExpiresAt: expires, UserID: user.ID}, nil
}

func createTemporaryOwner(ctx context.Context, prop *models.Property, row PropertyOwnerRow, password string, expires time.Time) (models.User, error) {
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return models.User{}, err
	}
	user := models.User{PropertyID: &prop.ID, Name: row.Name, Email: row.Email, Password: hashed,
		EmailDeviceCheck: true, MustChangePassword: true, TemporaryPasswordExpiresAt: &expires}
	if err := model.Create(ctx, &user); err != nil {
		if db.IsUniqueViolation(err) {
			return models.User{}, ErrPartnerEmailInUse
		}
		return models.User{}, err
	}
	role, err := model.Query[models.Role]().WhereEq("property_id", prop.ID).WhereEq("default_role", models.RoleOwner).First(ctx)
	if err != nil {
		return models.User{}, err
	}
	return user, model.Create(ctx, &models.PropertyMembership{PropertyID: prop.ID, UserID: user.ID, RoleID: role.ID})
}
