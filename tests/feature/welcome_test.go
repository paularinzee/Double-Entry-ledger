package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheDashboardRequiresAuthentication(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertRedirect("/login")
}
