package feature_test

import (
	"testing"

	laravel "go.laravel.com"

	"app/tests"
)

func TestTheWelcomePageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").
		AssertOK().
		AssertViewIs("welcome").
		AssertViewHas("LaravelVersion", laravel.Version).
		AssertSee("Laravel Go v" + laravel.Version)
}

func TestMissingPagesRenderTheErrorView(t *testing.T) {
	client := tests.New(t)

	client.Get("/missing").AssertNotFound().AssertViewIs("errors.4xx").AssertSee("Not Found")
}
