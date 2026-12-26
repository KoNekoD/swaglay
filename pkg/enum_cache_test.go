package swaglay_test

import (
	"reflect"
	"testing"

	swaglay "github.com/KoNekoD/swaglay/pkg"
	"github.com/KoNekoD/swaglay/pkg/rest"
	"github.com/KoNekoD/swaglay/pkg/rest/testdata/states"
)

func TestModelAndQueryShareEnumPackage(t *testing.T) {
	swaglay.SetupApi("store")
	t.Cleanup(func() { swaglay.Api = nil })
	_, schema, err := swaglay.Api.RegisterModel(rest.ModelOf[states.Phase]())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(schema.Enum, []any{"pending", "ready"}) {
		t.Fatal(schema.Enum)
	}

	// The query uses a different type from the same package. A second load would fail.
	t.Setenv("PATH", t.TempDir())
	type Filter struct {
		Number *states.Number `json:"number"`
	}
	swaglay.RegisterHandlerI[Filter]("items", "/items", "GET", "List items")
	spec, err := swaglay.Api.Spec()
	if err != nil {
		t.Fatal(err)
	}
	params := spec.Paths.Find("/items").Get.Parameters
	if len(params) != 1 {
		t.Fatalf("expected one parameter, got %d", len(params))
	}
	if got := params[0].Value.Schema.Value.Enum; !reflect.DeepEqual(got, []any{1, 2}) {
		t.Fatal(got)
	}
}
