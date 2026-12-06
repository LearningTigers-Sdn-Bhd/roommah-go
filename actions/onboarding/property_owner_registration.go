package onboarding

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/actions/access"
	"app/models"
)

func RegisterPropertyOwner(ctx context.Context, name, email, password, propertyName, signupCode string) (*models.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	passwordHash, err := hash.Make(ctx, password)
	if err != nil {
		return nil, err
	}

	user, err := db.TransactionValue(ctx, func(ctx context.Context) (*models.User, error) {
		exists, err := db.SelectOne[bool](ctx, "select exists(select 1 from users where lower(email) = ?)", email)
		if err != nil || exists {
			return nil, err
		}

		propertyInput, err := registrationProperty(ctx, propertyName, signupCode)
		if err != nil {
			return nil, err
		}
		prop, err := CreateProperty(ctx, nil, propertyInput)
		if err != nil {
			return nil, err
		}
		user := models.User{
			Name: strings.TrimSpace(name), Email: email, Password: passwordHash,
			PropertyID: new(prop.ID), EmailDeviceCheck: true,
		}
		if err := model.Create(ctx, &user); err != nil {
			if db.IsUniqueViolation(err) {
				return nil, access.ErrEmailAlreadyRegistered
			}
			return nil, err
		}
		role, err := model.Query[models.Role]().WhereEq("property_id", prop.ID).WhereEq("default_role", models.RoleOwner).First(ctx)
		if err != nil {
			return nil, err
		}
		membership := models.PropertyMembership{PropertyID: prop.ID, UserID: user.ID, RoleID: role.ID}
		if err := model.Create(ctx, &membership); err != nil {
			return nil, err
		}
		return &user, nil
	})
	if errors.Is(err, access.ErrEmailAlreadyRegistered) {
		return nil, nil
	}
	return user, err
}

func registrationProperty(ctx context.Context, name, signupCode string) (CreatePropertyInput, error) {
	input := CreatePropertyInput{Name: name, Prefix: "RM"}
	if signupCode == "" {
		return input, nil
	}
	partner, err := db.SelectOne[models.Partner](ctx, "select * from partners where signup_code=? and status='active' for share", signupCode)
	if db.IsNotFound(err) {
		return input, nil
	}
	if err != nil {
		return input, err
	}
	input.PartnerID, input.Prefix = &partner.ID, partner.CodePrefix
	return input, nil
}
