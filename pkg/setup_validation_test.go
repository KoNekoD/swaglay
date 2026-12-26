package swaglay_test

import (
	"slices"
	"testing"

	swaglay "github.com/KoNekoD/swaglay/pkg"
	"github.com/KoNekoD/swaglay/pkg/rest"
)

func TestSetupApiRequestValidationTag(t *testing.T) {
	previous := swaglay.Api
	t.Cleanup(func() { swaglay.Api = previous })

	type Input struct {
		Enabled *bool   `json:"enabled" binding:"required"`
		Label   *string `json:"label" rules:"required"`
		Other   *string `json:"other" validate:"required"`
	}
	check := func(want ...string) {
		t.Helper()
		swaglay.Api.Post("/flags").HasRequestModel(rest.ModelOf[Input]()).HasResponseModel(200, rest.ModelOf[Input]())
		spec, err := swaglay.Api.Spec()
		if err != nil {
			t.Fatal(err)
		}
		body := spec.Paths.Value("/flags").Post.RequestBody.Value
		got := body.Content["application/json"].Schema.Value.Required
		if !slices.Equal(got, want) {
			t.Fatalf("required fields = %v, want %v", got, want)
		}
	}
	swaglay.SetupApi("Example")
	check("enabled")
	swaglay.SetupApi("Example", swaglay.WithRequestValidationTag("rules"))
	check("label")
	swaglay.SetupApi("Example", swaglay.WithRequestValidationTag(""))
	check()
	swaglay.SetupApi("Example")
	check("enabled")
}
