package seeders

import (
	"context"
	"errors"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/hash"
)

// AdminSeeder creates one platform admin from ADMIN_EMAIL and ADMIN_PASSWORD,
// or resets that admin's password. It never touches a non-admin account.
func AdminSeeder(email, password string) laravel.Seeder {
	return laravel.Seeder{Name: "admin", Run: func(ctx context.Context) error {
		email = strings.ToLower(strings.TrimSpace(email))
		if email == "" || len(password) < 8 {
			return errors.New("set ADMIN_EMAIL and an ADMIN_PASSWORD of at least eight characters")
		}
		hashed, err := hash.Make(ctx, password)
		if err != nil {
			return err
		}
		_, err = db.Exec(ctx, `insert into users (name, email, password, is_admin, email_verified_at, created_at, updated_at)
			values ('Platform Admin', ?, ?, true, now(), now(), now())
			on conflict (email) do update set password = excluded.password, updated_at = now()
			where users.is_admin`, email, hashed)
		return err
	}}
}
