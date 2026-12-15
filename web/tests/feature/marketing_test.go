package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestTheLandingPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Welcome")
}

func TestTheLandingPageStaysOpenToSignedInUsers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/").AssertOK().AssertInertia("Welcome")
}

func TestThePricingPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/pricing").AssertOK().AssertInertia("Pricing")
}

func TestTheLandingPageHasSocialPreviewTags(t *testing.T) {
	client := tests.New(t)

	client.Get("/").
		AssertOK().
		AssertSee("og:image").
		AssertSee("/og.png").
		AssertSee("summary_large_image").
		AssertSee("og:video").
		AssertSee("/og.mp4")
}
