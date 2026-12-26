package rest

import (
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
)

// Resolve references first so that a required field can use a non-nullable
// copy of an enum without changing other uses of the same component.
func (api *API) applyRequestValidation(spec *openapi3.T) {
	for path, methods := range api.Routes {
		for method, route := range methods {
			op := spec.Paths.Value(string(path)).GetOperation(string(method))
			if op.RequestBody == nil {
				continue
			}
			media := op.RequestBody.Value.Content["application/json"]
			if media == nil {
				continue
			}
			typ := route.Models.Request.Type
			if typ.Kind() == reflect.Pointer {
				typ = typ.Elem()
			}
			if typ.Kind() != reflect.Struct {
				continue
			}
			media.Schema = requiredInputFields(media.Schema, typ, api.RequestValidationTag)
		}
	}
}

func requiredInputFields(ref *openapi3.SchemaRef, typ reflect.Type, tag string) *openapi3.SchemaRef {
	// Copy only when a field is constrained. A response can reuse this DTO.
	var input *openapi3.Schema
	for i := range typ.NumField() {
		field := typ.Field(i)
		rule, _, _ := strings.Cut(field.Tag.Get(tag), ",")
		if !field.IsExported() || field.Anonymous || rule != "required" {
			continue
		}
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if name == "" {
			name = field.Name
		}
		prop := ref.Value.Properties[name]
		if name == "-" || prop == nil {
			continue
		}
		if input == nil {
			clone := *ref.Value
			clone.Nullable = false
			clone.Properties = maps.Clone(clone.Properties)
			clone.Required = slices.Clone(clone.Required)
			input = &clone
		}
		if !slices.Contains(input.Required, name) {
			input.Required = append(input.Required, name)
		}
		if prop.Value.Nullable {
			value := *prop.Value
			value.Nullable = false
			input.Properties[name] = openapi3.NewSchemaRef("", &value)
		}
	}
	if input == nil {
		return ref
	}
	return openapi3.NewSchemaRef("", input)
}
