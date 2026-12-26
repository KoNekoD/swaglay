package swaglay_fiber

import (
	"testing"

	swaglay "github.com/KoNekoD/swaglay/pkg"
	"github.com/gofiber/fiber/v3"
)

func TestRequiredJSONBody(t *testing.T) {
	oldAPI, oldFiber, oldApp := swaglay.Api, Fiber, FiberApp
	t.Cleanup(func() { swaglay.Api, Fiber, FiberApp = oldAPI, oldFiber, oldApp })
	swaglay.SetupApi("test")
	FiberApp = fiber.New()
	Fiber = FiberApp

	type Input struct {
		Name *string `json:"name"`
	}
	input := func(*Input, fiber.Ctx) error { return nil }
	empty := func(fiber.Ctx) error { return nil }
	PostI("items", "/items", input, "create")
	PutIO("items", "/items", func(*Input, fiber.Ctx) (Input, error) { return Input{}, nil }, "update")
	DeleteI("items", "/items", input, "delete")
	Post("items", "/empty", empty, "reset")
	Put("items", "/empty", empty, "refresh")

	spec, err := swaglay.Api.Spec()
	if err != nil {
		t.Fatal(err)
	}
	items := spec.Paths.Value("/items")
	for _, method := range []string{"POST", "PUT"} {
		body := items.GetOperation(method).RequestBody
		if body == nil || !body.Value.Required {
			t.Errorf("%s must require a JSON body", method)
		}
		if spec.Paths.Value("/empty").GetOperation(method).RequestBody != nil {
			t.Errorf("%s without input must omit the request body", method)
		}
	}
	if len(spec.Components.Schemas["Input"].Value.Required) != 0 {
		t.Error("requiring a body must leave optional fields optional")
	}
	if body := items.Delete.RequestBody; body != nil && body.Value.Required {
		t.Error("DELETE must not require a JSON body")
	}
}
