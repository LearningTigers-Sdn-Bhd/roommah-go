package fixtures

import (
	"testing"

	"go.laravel.com/feature"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions/doorlocks"
	"app/actions/ledger"
	"app/database/factories"
	"app/features"
	"app/models"
)

func TtlockTestEnv() laraveltest.Option {
	return laraveltest.Env(map[string]string{
		"TTLOCK_BASE_URL":      "https://ttlock.fake.test",
		"TTLOCK_CLIENT_ID":     "ttlock_client_test",
		"TTLOCK_CLIENT_SECRET": "ttlock_secret_test",
	})
}

func SeedTTLockFixture(t *testing.T, client *laraveltest.Client, hasGateway bool, mode models.PasscodeMode, timing models.PasscodeIssueTiming) (models.Property, models.User, models.UnitType, models.Unit, models.Unit, models.RatePlan, models.DoorLock, models.DoorLock) {
	t.Helper()
	ctx := client.Context()
	prop := client.Create(factories.Property)
	owner := client.Create(factories.OwnerOf(prop))
	_ = ledger.SeedPropertyDefaults(ctx, &prop)
	if err := feature.For(&prop).Activate(ctx, features.DoorLocks); err != nil {
		t.Fatal(err)
	}
	ut := client.Create(factories.UnitType.For("property", prop))
	u1 := client.Create(factories.Unit.For("property", prop).For("unit_type", ut))
	u2 := client.Create(factories.Unit.For("property", prop).For("unit_type", ut))
	plan := client.Create(factories.RatePlan.For("property", prop).For("unit_type", ut))

	if _, err := doorlocks.SaveDoorLockConnection(ctx, &prop, &owner, doorlocks.SaveDoorLockConnectionInput{
		Username: "host@ttlock.test", Password: "secret-password", Enabled: true,
		PasscodeMode: mode, PasscodeLength: 6, IssueTiming: timing,
	}); err != nil {
		t.Fatal(err)
	}
	l1 := models.DoorLock{PropertyID: prop.ID, UnitID: new(u1.ID), Provider: models.LockProviderTTLock, TTLockLockID: new(int64(1001)), Name: "Unit 1 Lock", HasGateway: hasGateway}
	l2 := models.DoorLock{PropertyID: prop.ID, UnitID: new(u2.ID), Provider: models.LockProviderTTLock, TTLockLockID: new(int64(1002)), Name: "Unit 2 Lock", HasGateway: hasGateway}
	if err := model.Create(ctx, &l1); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &l2); err != nil {
		t.Fatal(err)
	}
	return prop, owner, ut, u1, u2, plan, l1, l2
}
