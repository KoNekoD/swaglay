package swaglay_test

import (
	"fmt"
	"net/http"
	"reflect"
	"testing"

	swaglay "github.com/KoNekoD/swaglay/pkg"
	"github.com/KoNekoD/swaglay/pkg/rest/testdata/states"
	"github.com/getkin/kin-openapi/openapi3"
)

// BenchmarkEnumDiscovery measures one fresh document per iteration, including
// the first package load. Only the number of routes reusing that package varies.
func BenchmarkEnumDiscovery(b *testing.B) {
	type Item struct {
		Phase states.Phase `json:"phase"`
	}
	type Filter struct {
		Number *states.Number `json:"number"`
	}

	previous := swaglay.Api
	b.Cleanup(func() { swaglay.Api = previous })
	for _, queries := range []int{0, 1, 10} {
		b.Run(fmt.Sprintf("queries=%d", queries), func(b *testing.B) {
			paths := make([]string, queries)
			for i := range paths {
				paths[i] = fmt.Sprintf("/items/list-%d", i)
			}
			var spec *openapi3.T
			b.ReportAllocs()
			for b.Loop() {
				swaglay.SetupApi("store")
				swaglay.RegisterHandlerO[Item]("items", "/items", http.MethodGet, "List items")
				for _, path := range paths {
					swaglay.RegisterHandlerI[Filter]("items", path, http.MethodGet, "")
				}
				var err error
				spec, err = swaglay.Api.Spec()
				if err != nil {
					b.Fatal(err)
				}
			}
			// A missing enum must not look like a performance improvement.
			phase := spec.Components.Schemas["Phase"]
			if phase == nil || !reflect.DeepEqual(phase.Value.Enum, []any{"pending", "ready"}) {
				b.Fatal("unexpected Phase enum")
			}
			for _, path := range paths {
				params := spec.Paths.Find(path).Get.Parameters
				if len(params) != 1 || !reflect.DeepEqual(params[0].Value.Schema.Value.Enum, []any{1, 2}) {
					b.Fatalf("%s: unexpected Number enum", path)
				}
			}
		})
	}
}
