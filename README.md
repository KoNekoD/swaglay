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

### Generating and serving OpenAPI

Use the same application function to register routes at build time and at
server startup. It initializes the Fiber adapter and declares the endpoints.

```go
// Build command
collector := swaglay.BeginOpenAPICollection("Store")
registerRoutes()
spec, err := collector.Spec()
// Check err, then serialize spec and package it with the server.
```

```go
// Server startup
swaglay.DisableOpenAPICollection()
registerRoutes()
// Serve the packaged JSON separately.
```

`BeginOpenAPICollection` replaces the current document. The legacy
`SetupApi` function still starts a fresh document. Disabling collection
sets `swaglay.Api` to nil and skips model and operation discovery.
Fiber still installs handlers and middleware. Select the mode before
registration. The collector is process-wide and cannot be switched concurrently.

### How to test.

```shell
make run_tests

# If coverage needed
make run_coverage_test
```
