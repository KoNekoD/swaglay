package rest

import (
	"reflect"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

type flagInput struct {
	Enabled *bool   `json:"enabled,omitempty" binding:"required"`
	Label   *string `json:"label" binding:"required,min=1"`
	Note    *string `json:"note" binding:"required_if=Enabled true"`
	Values  []*int  `json:"values,omitempty" binding:"omitempty,dive,required"`
}

func TestRequestValidationTag(t *testing.T) {
	api := NewAPI("test")
	model := ModelOf[flagInput]()
	api.Post("/flags").HasRequestModel(model).HasResponseModel(200, model)
	schema := func(tag string) (*openapi3.Schema, *openapi3.Schema) {
		t.Helper()
		api.RequestValidationTag = tag
		spec, err := api.Spec()
		if err != nil {
			t.Fatal(err)
		}
		op := spec.Paths.Value("/flags").Post
		request := op.RequestBody.Value.Content["application/json"].Schema.Value
		response := op.Responses.Status(200).Value.Content["application/json"].Schema.Value
		return request, response
	}
	input, output := schema("binding")
	for _, body := range []map[string]any{{}, {"enabled": nil, "label": "ok"}, {"enabled": false}, {"enabled": false, "label": nil}} {
		if input.VisitJSON(body) == nil {
			t.Errorf("accepted invalid request %v", body)
		}
	}
	if err := input.VisitJSON(map[string]any{"enabled": false, "label": "ok"}); err != nil {
		t.Error(err)
	}
	original, _ := schema("")
	for _, s := range []*openapi3.Schema{output, original} {
		if err := s.VisitJSON(map[string]any{"enabled": nil}); err != nil {
			t.Errorf("changed shared schema: %v", err)
		}
	}
}

func TestRequiredFieldKeepsSharedEnumNullable(t *testing.T) {
	type input struct {
		Mode     *string `json:"mode" validate:"required"`
		Previous *string `json:"previous"`
	}
	enum := openapi3.NewStringSchema().WithEnum("read", "write").WithNullable()
	shared := openapi3.NewSchemaRef("#/components/schemas/Mode", enum)
	schema := openapi3.NewObjectSchema()
	schema.Properties = openapi3.Schemas{"mode": shared, "previous": shared}
	ref := requiredInputFields(openapi3.NewSchemaRef("", schema), reflect.TypeFor[input](), "validate")
	fields := ref.Value.Properties
	if fields["mode"].Ref != "" || fields["mode"].Value.Nullable || len(fields["mode"].Value.Enum) != 2 {
		t.Fatal("expected a non-nullable enum on the required field")
	}
	if fields["previous"] != shared || !enum.Nullable || schema.Properties["mode"] != shared {
		t.Fatal("changed the original enum reference")
	}
}
