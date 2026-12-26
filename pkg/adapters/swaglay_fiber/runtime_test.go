package swaglay_fiber_test

import (
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	swaglay "github.com/KoNekoD/swaglay/pkg"
	adapter "github.com/KoNekoD/swaglay/pkg/adapters/swaglay_fiber"
	"github.com/gofiber/fiber/v3"
)

type state string

const ready state = "ready"

type item struct {
	State state `json:"state"`
}

func TestRoutesOnlyWithoutGo(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	app := fiber.New()
	adapter.FiberApp = app
	adapter.Fiber = app.Group("/api")
	swaglay.DisableOpenAPICollection()
	t.Cleanup(func() {
		adapter.FiberApp = nil
		adapter.Fiber = nil
		swaglay.SetupApi("test")
	})
	handle := func(input *item, ctx fiber.Ctx) (item, error) {
		if ctx.Params("id") != "42" || input.State != ready || ctx.Locals("checked") != true {
			t.Error("missing parameter, input or middleware")
		}
		return *input, nil
	}
	check := func(ctx fiber.Ctx) error {
		if ctx.Locals("input").(*item).State != ready {
			t.Error("input missing before middleware")
		}
		ctx.Locals("checked", true)
		return ctx.Next()
	}
	adapter.PostIO("items", "/items/{id}", handle, "Update item", adapter.Opts{
		UseWithInput: true, Uses: []fiber.Handler{check},
	})
	req := httptest.NewRequest("POST", "/api/items/42", strings.NewReader(`{"state":"ready"}`))
	req.Header.Set("Content-Type", "application/json")
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil || res.StatusCode != 200 || string(body) != `{"state":"ready"}` {
		t.Fatalf("HTTP %d, body %s, error %v", res.StatusCode, body, err)
	}

	if swaglay.Api != nil {
		t.Fatal("routes-only registration created a document")
	}
	// Explicitly switching back must restore normal collection.
	collector := swaglay.BeginOpenAPICollection("example")
	swaglay.RegisterHandler("items", "/items", "GET", "List items")
	spec, err := collector.Spec()
	if err != nil {
		t.Fatal(err)
	}
	if spec.Paths.Find("/items") == nil {
		t.Fatal("missing operation after resuming OpenAPI collection")
	}
}

func TestSetupApiStartsFreshDocument(t *testing.T) {
	previous := swaglay.BeginOpenAPICollection("first")
	swaglay.RegisterHandler("items", "/items", "GET", "List items")
	swaglay.DisableOpenAPICollection()
	swaglay.SetupApi("second")
	if swaglay.Api == nil || swaglay.Api == previous {
		t.Fatal("expected a fresh collector")
	}
	swaglay.RegisterHandler("orders", "/orders", "GET", "List orders")
	spec, err := swaglay.Api.Spec()
	if err != nil {
		t.Fatal(err)
	}
	if spec.Paths.Find("/orders") == nil || spec.Paths.Find("/items") != nil {
		t.Fatal("legacy registration did not start a fresh document")
	}
}
