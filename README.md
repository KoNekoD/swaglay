# SwagLay - Swagger Overlay

High performance wrapper for swagger documentation in golang.

[![GoDoc](https://godoc.org/github.com/KoNekoD/swaglay/stm?status.svg)](https://godoc.org/github.com/KoNekoD/swaglay/pkg)

### Usage

See example fiber
project [here](https://github.com/KoNekoD/swaglay/tree/main/tests/examples/fiber).

### Features

- [x] Fast: Documentation is generated transparently before announcing roots and does not appear anywhere further on
- [x] OpenAPI 3 generation. All registered routes are collected in a global `rest.API` and can be exported with `Api.Spec()`.
- [x] Generic route registration: Define handlers with input and output types using helpers like `RegisterHandlerIO` or Fiber adapter functions such as `GetIO`. The library automatically registers the models in the API specification.
- [x] Context aware DTOs. Structs implementing `AwareCtx` receive the current request context allowing handlers to access request data directly.
- [x] Support GET, POST, PUT, DELETE methods
	- [x] Automatically decode and validate query string(GET and DELETE)
	- [x] Automatically decode and validate JSON body(POST and PUT)
- [x] Customisable schemas. Use `rest.ModelOpts` like `WithDescription`, `WithNullable` or `WithEnumValues` to fine tune the generated schema.
- [x] Custom Error handling
	- [x] Common errors
	- [x] Validation errors

### Examples

- [x] [Fiber](https://github.com/KoNekoD/swaglay/tree/main/tests/examples/fiber)

### Documentation

- [API Reference](https://godoc.org/github.com/KoNekoD/swaglay/pkg)

The library revolves around a global instance of `Api` created via `SetupApi`.
Handlers are registered using the generic helper functions from.
Once all handlers have been added, call `Api.Spec()` to get
the value of `openapi3.T` and represent it as JSON.

### How to test.

```shell
make run_tests

# If coverage needed
make run_coverage_test
```

### Benchmark enum discovery

Run from the module root with Go 1.25 or newer.

```sh
GOMAXPROCS=4 go test ./pkg -run '^$' -bench '^BenchmarkEnumDiscovery$' -benchmem -benchtime=5x -count=10
```

Each iteration creates a fresh API, registers a response model with a string enum
and generates the specification. The three cases add 0, 1 or 10 GET routes
whose query parameters use an integer enum from the same package. The first
case measures the cost without reuse. The benchmark checks the generated enum
values after timing. Allocation counts cover the Go benchmark process only.

To compare with an earlier revision, run the same command there with
`pkg/enum_benchmark_test.go` and `pkg/rest/testdata/states` copied from this
revision. Save each run to a separate file and run `benchstat before.txt after.txt`.
