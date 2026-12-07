package access

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/mail"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"

	"app/actions/core"
	"app/models"
)

const MaxStaffBulkRows = 200
const staffPasswordLifetime = 14 * 24 * time.Hour

type StaffBulkRow struct {
	Name   string `json:"name"`
	Email  string `json:"email"`
	RoleID int64  `json:"role_id"`
}

type StaffCredential struct {
	UserID    int64
	Name      string
	Email     string
	Role      string
	Password  string `json:"-"`
	ExpiresAt time.Time
}

type InvalidStaffRows struct{ Fields validation.Errors }

func (e *InvalidStaffRows) Error() string { return "check the staff rows" }

func GrantableStaffRoles(ctx context.Context, propertyID int64, owner bool) ([]models.Role, error) {
	roles, err := model.Query[models.Role]().WhereEq("property_id", propertyID).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	allowed := make([]models.Role, 0, len(roles))
	for _, role := range roles {
		if role.IsOwner() && !owner {
			continue
		}
		err := ensureActorHoldsRole(ctx, owner, role)
		if errors.Is(err, ErrRoleExceedsActor) {
			continue
		}
		if err != nil {
			return nil, err
		}
		allowed = append(allowed, role)
	}
	return allowed, nil
}

func BulkCreateStaff(ctx context.Context, prop *models.Property, actor *models.User, owner bool, input []StaffBulkRow, format string) ([]StaffCredential, error) {
	if len(input) == 0 || len(input) > MaxStaffBulkRows {
		return nil, invalidStaffRow("rows", "Enter between 1 and 200 staff members.")
	}
	return db.TransactionValue(ctx, func(ctx context.Context) ([]StaffCredential, error) {
		roles, err := GrantableStaffRoles(ctx, prop.ID, owner)
		if err != nil {
			return nil, err
		}
		rows, err := validateStaffRows(ctx, input, roles)
		if err != nil {
			return nil, err
		}
		return provisionStaffBatch(ctx, prop, actor, rows, roles, format)
	})
}

func validateStaffRows(ctx context.Context, input []StaffBulkRow, roles []models.Role) ([]StaffBulkRow, error) {
	rows := slices.Clone(input)
	var issues validation.Errors
	emailRows := make(map[string]int, len(rows))
	for i, row := range rows {
		prefix := fmt.Sprintf("rows.%d.", i)
		row.Name, row.Email = strings.TrimSpace(row.Name), strings.ToLower(strings.TrimSpace(row.Email))
		rows[i] = row
		if row.Name == "" || utf8.RuneCountInString(row.Name) > 255 {
			issues.Add(prefix+"name", "Enter a name up to 255 characters.")
		}
		address, err := mail.ParseAddress(row.Email)
		if err != nil || address.Address != row.Email || len(row.Email) > 255 {
			issues.Add(prefix+"email", "Enter a valid email.")
		} else if _, duplicate := emailRows[row.Email]; duplicate {
			issues.Add(prefix+"email", "This email is in the list twice.")
		} else {
			emailRows[row.Email] = i
		}
		if !slices.ContainsFunc(roles, func(role models.Role) bool { return role.ID == row.RoleID }) {
			issues.Add(prefix+"role_id", "Choose a role you are allowed to give.")
		}
	}
	if err := checkStaffEmails(ctx, emailRows, &issues); err != nil {
		return nil, err
	}
	if len(issues) > 0 {
		return nil, &InvalidStaffRows{Fields: issues}
	}
	return rows, nil
}

func checkStaffEmails(ctx context.Context, emailRows map[string]int, issues *validation.Errors) error {
	emails := make([]string, 0, len(emailRows))
	for email := range emailRows {
		emails = append(emails, email)
	}
	slices.Sort(emails)
	for _, email := range emails {
		if err := lockStaffEmail(ctx, email); err != nil {
			return err
		}
		exists, err := db.SelectOne[bool](ctx, `select exists(select from users where lower(email) = ?)
			or exists(select from staff_invitations where email = ? and accepted_at is null and revoked_at is null and expires_at > ?)`,
			email, email, date.Now(ctx))
		if err != nil {
			return err
		}
		if exists {
			issues.Add(fmt.Sprintf("rows.%d.email", emailRows[email]), "This email already has an account or an open invitation.")
		}
	}
	return nil
}

func lockStaffEmail(ctx context.Context, email string) error {
	_, err := db.Exec(ctx, `select pg_advisory_xact_lock(hashtext(?))`, "staff-email:"+email)
	return err
}

func provisionStaffBatch(ctx context.Context, prop *models.Property, actor *models.User, rows []StaffBulkRow, roles []models.Role, format string) ([]StaffCredential, error) {
	roleNames := make(map[int64]string, len(roles))
	for _, role := range roles {
		roleNames[role.ID] = role.Name
	}
	credentials := make([]StaffCredential, 0, len(rows))
	ids := make([]int64, 0, len(rows))
	for i, row := range rows {
		credential, err := provisionStaff(ctx, prop.ID, row, roleNames[row.RoleID])
		if errors.Is(err, ErrEmailAlreadyRegistered) {
			return nil, invalidStaffRow(fmt.Sprintf("rows.%d.email", i), "This email already has an account.")
		}
		if err != nil {
			return nil, err
		}
		if err := core.LogActivity(ctx, &prop.ID, actor, "staff.created-with-temp-password", "user", credential.UserID, nil); err != nil {
			return nil, err
		}
		credentials = append(credentials, credential)
		ids = append(ids, credential.UserID)
	}
	return credentials, core.LogActivity(ctx, &prop.ID, actor, "staff.temp-passwords-exported", "property", prop.ID,
		map[string]any{"user_ids": ids, "format": format})
}

func provisionStaff(ctx context.Context, propertyID int64, row StaffBulkRow, role string) (StaffCredential, error) {
	password := rand.Text() + "-a9"
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return StaffCredential{}, err
	}
	now := date.Now(ctx)
	expires := now.Add(staffPasswordLifetime)
	user := models.User{PropertyID: &propertyID, Name: row.Name, Email: row.Email, Password: hashed,
		EmailVerifiedAt: &now, MustChangePassword: true, TemporaryPasswordExpiresAt: &expires, EmailDeviceCheck: true}
	if err := model.Create(ctx, &user); db.IsUniqueViolation(err) {
		return StaffCredential{}, ErrEmailAlreadyRegistered
	} else if err != nil {
		return StaffCredential{}, err
	}
	member := models.PropertyMembership{PropertyID: propertyID, UserID: user.ID, RoleID: row.RoleID}
	if err := model.Create(ctx, &member); err != nil {
		return StaffCredential{}, err
	}
	return StaffCredential{UserID: user.ID, Name: row.Name, Email: row.Email, Role: role, Password: password, ExpiresAt: expires}, nil
}

func invalidStaffRow(path, message string) *InvalidStaffRows {
	var issues validation.Errors
	issues.Add(path, message)
	return &InvalidStaffRows{Fields: issues}
}
