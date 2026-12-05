package commissions_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests/fixtures"
)

// Payouts are the platform's money to the property, so only the property owner may
// change where they go. A manager given payouts.view and settings.manage still cannot.
func TestOnlyThePropertyOwnerCanChangeThePayoutAccount(t *testing.T) {
	b := newDirectBooking(t)
	ctx := b.ctx()
	// An open period keeps the payouts page visible whatever today is.
	if _, err := db.Exec(ctx, "insert into property_commission_periods (property_id, service, starts_on) values (?, 'channel_manager', '2000-01-01')", b.property.ID); err != nil {
		t.Fatal(err)
	}
	role := models.Role{PropertyID: b.property.ID, Name: "Finance lead"}
	if err := model.Create(ctx, &role); err != nil {
		t.Fatal(err)
	}
	for _, perm := range []models.Permission{models.PermPayoutsView, models.PermSettingsManage} {
		if _, err := db.Exec(ctx, "insert into role_permissions (role_id, permission) values (?, ?)", role.ID, string(perm)); err != nil {
			t.Fatal(err)
		}
	}
	manager := b.client.Create(factories.User.State(factories.ForProperty(b.property)))
	fixtures.AttachMembership(t, b.client, b.property, manager, role)
	owner := b.client.Create(factories.OwnerOf(b.property))
	path := "/p/" + b.property.Code + "/finance/payouts/account"
	form := url.Values{"bank": {"Maybank"}, "beneficiary": {"Property Sdn Bhd"}, "account": {"5123 4567 8901"}}

	b.client.ActingAs(&manager).Get("/p/" + b.property.Code + "/finance/payouts").AssertOK()
	b.client.ActingAs(&manager).Put(path, form).AssertForbidden()
	b.client.AssertDatabaseMissing("property_payout_accounts", map[string]any{"property_id": b.property.ID})

	b.client.ActingAs(&owner).Put(path, form).AssertRedirect("/p/" + b.property.Code + "/finance/payouts")
	b.client.AssertDatabaseHas("property_payout_accounts", map[string]any{"property_id": b.property.ID, "last_four": "8901"})
}
