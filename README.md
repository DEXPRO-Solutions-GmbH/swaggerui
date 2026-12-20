# Swagger UI Handler For Go

[![Go Reference](https://pkg.go.dev/badge/github.com/fabiante/swaggerui/v2.svg)](https://pkg.go.dev/github.com/fabiante/swaggerui/v2)
[![Go Report Card](https://goreportcard.com/badge/github.com/fabiante/swaggerui/v2)](https://goreportcard.com/report/github.com/fabiante/swaggerui/v2)

This project serves an OpenAPI spec and Swagger UI through the standard `net/http` interfaces.
The handler can be integrated with a `net/http` server, Gin, or Fiber.

## Installing

```shell
go get github.com/fabiante/swaggerui/v2
```

## Usage

For framework integrations, I recommend defining a small adapter function in your application. It registers the library's routes on the framework router and forwards matching requests to the library's `http.Handler`. The examples below show the adapter function separately from its usage.

### Gin

The Gin adapter can also be registered on a route group with a prefix. Put the function in a file such as `swaggerui_gin.go`:

```go
package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func registerSwaggerUI(router gin.IRoutes, handler http.Handler) {
	serve := func(c *gin.Context) {
		handler.ServeHTTP(c.Writer, c.Request)
	}

	router.GET("/openapi.yml", serve)
	router.GET("/swaggerui", serve)
	router.GET("/swagger-ui", serve)
	router.GET("/swagger-ui/*filepath", serve)
}
```

Create the handler from your OpenAPI spec, then register it on your existing Gin router:

```go
package main

import (
	"github.com/fabiante/swaggerui/v2"
	"github.com/gin-gonic/gin"
)

func main() {
	openAPISpec := []byte(`openapi: 3.0.3
info:
  title: Example API
  version: 1.0.0
paths: {}
`)
	handler, err := swaggerui.NewHandler(openAPISpec, swaggerui.WithAddServerUrls())
	if err != nil {
		panic(err)
	}

	router := gin.Default() // or an existing Gin router / route group
	registerSwaggerUI(router, handler)
	if err := router.Run(":8080"); err != nil {
		panic(err)
	}
}
```

### Fiber

Fiber accepts a standard `http.Handler` directly on routes. Put the adapter function in a file such as `swaggerui_fiber.go`:

```go
package main

import (
	"net/http"

	"github.com/gofiber/fiber/v3"
)

func registerSwaggerUI(app *fiber.App, handler http.Handler) {
	app.Get("/openapi.yml", handler)
	app.Get("/swaggerui", handler)
	app.Get("/swagger-ui", handler)
	app.Get("/swagger-ui/*", handler)
}
```

Create the handler from your OpenAPI spec, then register it on your existing Fiber app:

```go
package main

import (
	"github.com/fabiante/swaggerui/v2"
	"github.com/gofiber/fiber/v3"
)

func main() {
	openAPISpec := []byte(`openapi: 3.0.3
info:
  title: Example API
  version: 1.0.0
paths: {}
`)
	handler, err := swaggerui.NewHandler(openAPISpec, swaggerui.WithAddServerUrls())
	if err != nil {
		panic(err)
	}

	app := fiber.New() // or an existing Fiber app
	registerSwaggerUI(app, handler)
	if err := app.Listen(":8080"); err != nil {
		panic(err)
	}
}
```

### Embedding OpenAPI

Use Go's `embed` package to include the OpenAPI YAML file in the application binary. The path in the `go:embed` directive is relative to the Go source file.

```go
package main

import (
	_ "embed"
	"log"
	"net/http"

	"github.com/fabiante/swaggerui/v2"
)

//go:embed openapi.yml
var openAPISpec []byte

func main() {
	handler, err := swaggerui.NewHandler(openAPISpec)
	if err != nil {
		log.Fatal(err)
	}

	log.Fatal(http.ListenAndServe(":8080", handler))
}
```

Place `openapi.yml` next to this Go source file. It is embedded at build time and does not need to be deployed separately.

## Maintenance

### SwaggerUI upgrade

The embedded distribution is currently `swagger-ui-dist` v5.36.0, downloaded from the official npm registry. To upgrade it:

1. Select the latest stable version from https://www.npmjs.com/package/swagger-ui-dist and download that exact version with `npm pack swagger-ui-dist@<version>`.
2. Extract the tarball. Remove the old static files from `dist/`, then copy the package's `favicon-*.png`, `index.css`, `index.html`, `oauth2-redirect.html`, `oauth2-redirect.js`, and `swagger-*` files. Do not copy npm metadata or helper files such as `package.json`, `index.js`, or `absolute-path.js`.
3. Apply `patch-swagger-ui-initializer.patch` to the unmodified upstream `dist/swagger-initializer.js` with `git apply --check patch-swagger-ui-initializer.patch` followed by `git apply patch-swagger-ui-initializer.patch`.
4. Run `go test ./...`. The handler tests verify that the patched initializer, JavaScript bundles, stylesheet, and OAuth redirect script are served from prefixed URLs, and that the initializer points to this handler's `/openapi.yml` rather than the Swagger Petstore example.

The initializer resolves `../openapi.yml` relative to the Swagger UI page URL. This works both at the root and when the handler is mounted under a path prefix.
