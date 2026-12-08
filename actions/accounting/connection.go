package accounting

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/model"

	"app/actions/core"
	"app/features"
	"app/integrations/bukku"
	"app/models"
	"app/services"
)

var ErrConnection = errors.New("Save a Bukku access token, company subdomain and guest ledger account, and select a configured environment.")
var ErrConnectionChanged = errors.New("This journal was sent to a different Bukku company or environment. Restore that connection before retrying.")
var ErrPendingConfirmation = errors.New("Bukku has not confirmed the journal. Check the original reference in Bukku and retry the lookup.")
var ErrMapping = errors.New("Enter valid account codes for this property.")
var ErrBillingRequiresJournal = errors.New("Turn on automatic journal pushes to enable company billing.")

var subdomainPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)

type ConnectionInput struct {
	Token              string
	Subdomain          string
	GuestAccountCode   string
	Sandbox            bool
	Enabled            bool
	PushCompanyBilling bool
}

func Active(ctx context.Context, p *models.Property) (bool, error) {
	return feature.For(p).Active(ctx, features.AccountingIntegration)
}

func Connection(ctx context.Context, propertyID int64) (models.AccountingConnection, error) {
	c, err := model.Query[models.AccountingConnection]().WhereEq("property_id", propertyID).First(ctx)
	if db.IsNotFound(err) {
		return models.AccountingConnection{PropertyID: propertyID, Sandbox: true}, nil
	}
	return c, err
}

func Ready(ctx context.Context, c models.AccountingConnection) bool {
	gateway := services.From(ctx).Bukku
	return c.Enabled && c.HasCredentials() && c.GuestAccountCode != "" &&
		gateway != nil && gateway.Available(c.Sandbox)
}

func SaveConnection(ctx context.Context, p *models.Property, actor *models.User, input ConnectionInput) error {
	if input.PushCompanyBilling && !input.Enabled {
		return ErrBillingRequiresJournal
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockPropertyTx(ctx, p.ID); err != nil {
			return err
		}
		connection, err := Connection(ctx, p.ID)
		if err != nil {
			return err
		}
		if err := applyConnection(ctx, &connection, input); err != nil {
			return err
		}
		connection.PushCompanyBilling = input.PushCompanyBilling
		if input.PushCompanyBilling && connection.CompanyBillingSince == nil {
			businessDate, err := db.SelectOne[date.Date](ctx, "select business_date from properties where id = ?", p.ID)
			if err != nil {
				return err
			}
			connection.CompanyBillingSince = &businessDate
		}
		if connection.ID == 0 {
			err = model.Create(ctx, &connection)
		} else {
			err = model.Save(ctx, &connection)
		}
		if err != nil {
			return err
		}
		return core.LogActivity(ctx, &p.ID, actor, "accounting.connection_saved", "accounting_connection", connection.ID,
			map[string]any{"enabled": connection.Enabled, "sandbox": connection.Sandbox, "push_company_billing": connection.PushCompanyBilling})
	})
}

func applyConnection(ctx context.Context, c *models.AccountingConnection, f ConnectionInput) error {
	updatingDestination := c.Sandbox != f.Sandbox
	if updatingDestination {
		c.TokenEncrypted, c.SubdomainEncrypted = "", ""
	}
	previousSubdomain := c.SubdomainEncrypted
	if err := setConnectionSecrets(ctx, c, f); err != nil {
		return err
	}
	guest := strings.TrimSpace(f.GuestAccountCode)
	if updatingDestination || c.SubdomainEncrypted != previousSubdomain || f.Token != "" || guest != c.GuestAccountCode {
		c.LastError, c.LastTestedAt = nil, nil
	}
	c.Sandbox, c.GuestAccountCode = f.Sandbox, guest
	if f.Enabled && (!c.Enabled || updatingDestination || c.SubdomainEncrypted != previousSubdomain) {
		c.EnabledAt = new(date.Now(ctx))
	}
	c.Enabled = f.Enabled
	if c.Enabled && !Ready(ctx, *c) {
		return ErrConnection
	}
	return nil
}

func setConnectionSecrets(ctx context.Context, c *models.AccountingConnection, f ConnectionInput) error {
	subdomain := strings.ToLower(strings.TrimSpace(f.Subdomain))
	token := strings.TrimSpace(f.Token)
	if subdomain != "" {
		if !subdomainPattern.MatchString(subdomain) || len(subdomain) < 2 {
			return ErrConnection
		}
		previous, _ := crypt.DecryptString(ctx, c.SubdomainEncrypted)
		if previous != subdomain {
			if previous != "" {
				c.TokenEncrypted = ""
			}
			encrypted, err := crypt.EncryptString(ctx, subdomain)
			if err != nil {
				return err
			}
			c.SubdomainEncrypted = encrypted
		}
	}
	if token != "" {
		encrypted, err := crypt.EncryptString(ctx, token)
		if err != nil {
			return err
		}
		c.TokenEncrypted = encrypted
	}
	return nil
}

func provider(ctx context.Context, connection models.AccountingConnection) (bukku.Gateway, bukku.Credentials, error) {
	gateway := services.From(ctx).Bukku
	if gateway == nil || !gateway.Available(connection.Sandbox) || !connection.HasCredentials() {
		return nil, bukku.Credentials{}, ErrConnection
	}
	token, err := crypt.DecryptString(ctx, connection.TokenEncrypted)
	if err != nil {
		return nil, bukku.Credentials{}, ErrConnection
	}
	subdomain, err := crypt.DecryptString(ctx, connection.SubdomainEncrypted)
	if err != nil || !subdomainPattern.MatchString(subdomain) {
		return nil, bukku.Credentials{}, ErrConnection
	}
	return gateway, bukku.Credentials{Token: token, Subdomain: subdomain, Sandbox: connection.Sandbox}, nil
}

func companyDigest(c bukku.Credentials) string {
	digest := sha256.Sum256(fmt.Appendf(nil, "%t:%s", c.Sandbox, c.Subdomain))
	return hex.EncodeToString(digest[:])
}

func lockPropertyTx(ctx context.Context, propertyID int64) error {
	_, err := db.SelectOne[int64](ctx, "select id from properties where id = ? for update", propertyID)
	return err
}

func checkAccounts(codes []string, accounts map[string]int64) error {
	slices.Sort(codes)
	var missing []string
	for _, code := range slices.Compact(codes) {
		if accounts[code] <= 0 {
			missing = append(missing, code)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("%w Bukku does not have these active accounts: %s.", ErrMapping, strings.Join(missing, ", "))
	}
	return nil
}
