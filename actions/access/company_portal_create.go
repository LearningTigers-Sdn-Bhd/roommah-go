package access

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/db"

	"app/models"
)

type CompanyCreated struct {
	Company    models.Company
	Credential *CompanyPortalCredential
}

func CreateCompanyWithPortal(ctx context.Context, prop *models.Property, actor *models.User, input CreateCompanyInput, email *string, cutoff *int) (CompanyCreated, error) {
	if email == nil && cutoff == nil {
		company, err := CreateCompany(ctx, prop, actor, input)
		return CompanyCreated{Company: company}, err
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (CompanyCreated, error) {
		company, err := CreateCompany(ctx, prop, actor, input)
		if err != nil {
			return CompanyCreated{}, err
		}
		credential, err := setCompanyPortalTx(ctx, prop, actor, &company, email, cutoff)
		return CompanyCreated{Company: company, Credential: credential}, err
	})
}

type bulkPortalLogin struct {
	email  *string
	cutoff *int
}

func prepareBulkPortalLogins(ctx context.Context, rows []CompanyBulkRow) ([]bulkPortalLogin, error) {
	out := make([]bulkPortalLogin, len(rows))
	seen := map[string]bool{}
	var emails []string
	for i, row := range rows {
		field := fmt.Sprintf("rows.%d.", i)
		email, err := companyLoginEmail(optOf(row.PortalEmail))
		if err != nil {
			return nil, invalidCompanyField(field+"portal_email", err.Error())
		}
		if email != "" {
			if seen[email] {
				return nil, invalidCompanyField(field+"portal_email", "This portal login email is in the list twice.")
			}
			seen[email] = true
			emails = append(emails, email)
			out[i].email = &email
		}
		if raw := strings.TrimSpace(row.PortalCancelCutoffDays); raw != "" {
			cutoff, err := strconv.ParseInt(raw, 10, 32)
			if err != nil || cutoff < 0 {
				return nil, invalidCompanyField(field+"portal_cancel_cutoff_days", ErrCompanyPortalCutoff.Error())
			}
			out[i].cutoff = new(int(cutoff))
		}
	}
	slices.Sort(emails)
	for _, email := range emails {
		if err := lockStaffEmail(ctx, email); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func bulkCompanyPortalError(i int, err error) error {
	switch {
	case errors.Is(err, ErrCompanyPortalEmail), errors.Is(err, ErrCompanyPortalOtherKind),
		errors.Is(err, ErrCompanyPortalUnavailable), errors.Is(err, ErrCompanyPortalAlreadyLinked):
		return invalidCompanyField(fmt.Sprintf("rows.%d.portal_email", i), err.Error())
	default:
		return err
	}
}
