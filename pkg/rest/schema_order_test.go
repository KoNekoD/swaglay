package rest

import "testing"

func TestAnonymousResponseOrder(t *testing.T) {
	// Anonymous names are numbered as the generator first visits each model.
	api := NewAPI("store")
	api.Get("/b").HasResponseModel(200, ModelOf[struct{ B string }]())
	api.Post("/a").HasResponseModel(201, ModelOf[struct{ Created string }]())
	api.Get("/a").HasResponseModel(404, ModelOf[struct{ Error string }]()).HasResponseModel(200, ModelOf[struct{ A string }]())
	spec, err := api.Spec()
	if err != nil {
		t.Fatal(err)
	}
	for name, field := range map[string]string{
		"AnonymousType0": "A",
		"AnonymousType1": "Error",
		"AnonymousType2": "Created",
		"AnonymousType3": "B",
	} {
		ref := spec.Components.Schemas[name]
		if ref == nil || ref.Value.Properties[field] == nil {
			t.Errorf("%s should describe %s", name, field)
		}
	}
}
