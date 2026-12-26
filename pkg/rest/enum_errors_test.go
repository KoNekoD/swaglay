package rest

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

type brokenState string

func TestEnumPackageDiagnostics(t *testing.T) {
	// Load a broken copy of the package without breaking compilation of this test.
	typ := reflect.TypeOf(brokenState(""))
	t.Chdir(t.TempDir())
	t.Setenv("GOWORK", "off")
	if err := os.WriteFile("go.mod", []byte("module "+typ.PkgPath()+"\n\ngo 1.25.0\n"), 0600); err != nil {
		t.Fatal(err)
	}
	const source = `package rest

type brokenState string
const Ready brokenState = "ready"
const Pending brokenState = missingValue
`
	if err := os.WriteFile("states.go", []byte(source), 0600); err != nil {
		t.Fatal(err)
	}

	values, err := Get(typ)
	if err == nil || !strings.Contains(err.Error(), typ.PkgPath()) || !strings.Contains(err.Error(), "missingValue") {
		t.Fatalf("expected package and type error, got values %v, error %v", values, err)
	}
	if len(values) != 0 {
		t.Fatalf("returned a partial enum %v", values)
	}
}
