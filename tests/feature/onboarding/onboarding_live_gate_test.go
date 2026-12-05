package onboarding_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/factory"
	"go.laravel.com/feature"
	"go.laravel.com/urls"

	"app/database/factories"
	"app/features"
	"app/models"
	"app/tests"
)

func TestSetupPropertiesCanConfigureButCannotOperate(t *testing.T) {
	client := tests.New(t)
	for _, status := range []models.PropertyStatus{models.PropertyOnboarding, models.PropertyPendingApproval, models.PropertyRejected} {
		prop := client.Create(factories.Property.State(func(_ *factory.Faker, p *models.Property) { p.Status = status }))
		owner := client.Create(factories.OwnerOf(prop))
		feature.Fake(client.Context(), features.ChannelManager, true)
		feature.Fake(client.Context(), features.DoorLocks, true)
		base := "/p/" + prop.Code
		client.ActingAs(&owner).Get(base + "/settings/property").AssertOK()
		client.ActingAs(&owner).Get(base + "/night-audit").AssertForbidden()
		for _, path := range []string{
			"/night-audit", "/stays", "/stays/1/curlec-orders", "/stays/1/payments",
			"/stays/1/pre-check-in-link", "/stays/1/concierge-link",
			"/settings/channels/full-sync", "/settings/channels/structure-sync",
			"/settings/door-locks/passcodes", "/stays/1/passcodes/sync",
		} {
			client.ActingAs(&owner).Post(base+path, nil).AssertForbidden()
		}

		stay := client.Create(factories.Stay.For("property", prop))
		link, err := urls.TemporarySignedRoute(client.Context(), "guest.concierge.show", time.Hour, "code", prop.Code, "stay", stay.ID)
		if err != nil {
			t.Fatal(err)
		}
		signed, err := url.Parse(link)
		if err != nil {
			t.Fatal(err)
		}
		client.Get(signed.RequestURI()).AssertForbidden().AssertInertia("Guest/Error")
		other := client.Create(factories.Property)
		client.ActingAs(&owner).Post(fmt.Sprintf("/p/%s/stays", other.Code), nil).AssertNotFound()
	}
}
