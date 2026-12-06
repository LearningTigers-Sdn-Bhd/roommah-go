package pages_test

import (
	"testing"

	"app/tests"
)

func TestFeaturesAndPricingArePublic(t *testing.T) {
	client := tests.New(t)
	client.Get("/features").AssertOK().AssertInertia("Public/Features")
	client.Get("/pricing").AssertOK().AssertInertia("Public/Pricing")
}
