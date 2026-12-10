package pages_test

import (
	"testing"

	"app/tests"
)

func TestPublicPagesRedirectToHomepageSections(t *testing.T) {
	client := tests.New(t)
	client.Get("/").AssertOK().AssertInertia("Welcome")
	client.Get("/features").AssertRedirect("/#features")
	client.Get("/pricing").AssertRedirect("/#pricing")
	client.Get("/contact").AssertRedirect("/#contact")
}
