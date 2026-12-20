package swaggerui

import (
	_ "embed"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

//go:embed example.openapi.yml
var exampleSpec []byte

func TestHandler(t *testing.T) {
	handler, err := NewHandler(
		exampleSpec,
		WithOIDC("OAuth", "https://your.idp.domain/realms/some-realm/.well-known/openid-configuration"),
		WithAddServerUrls(),
	)

	require.NoError(t, err)

	t.Run("serves the OpenAPI spec", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "http://example.test/openapi.yml", nil)
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)

		require.Equal(t, http.StatusOK, res.Code)
		assert.Equal(t, "application/yaml; charset=utf-8", res.Header().Get("Content-Type"))
		assert.Contains(t, res.Body.String(), "https://example.test")
		assert.Contains(t, res.Body.String(), "https://your.idp.domain/realms/some-realm/.well-known/openid-configuration")
	})

	t.Run("serves the Swagger UI", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "http://example.test/swagger-ui/", nil)
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)

		require.Equal(t, http.StatusOK, res.Code)
		assert.Contains(t, res.Body.String(), "Swagger UI")
	})
}

func TestHandlerPrefixAndMethods(t *testing.T) {
	handler, err := NewHandler(exampleSpec, WithAddServerUrls())
	require.NoError(t, err)

	t.Run("supports a path prefix", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "http://example.test/prefix/openapi.yml", nil)
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)

		require.Equal(t, http.StatusOK, res.Code)
		assert.Contains(t, res.Body.String(), "https://example.test/prefix")
	})

	t.Run("redirects to the prefixed UI path", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "http://example.test/prefix/swaggerui", nil)
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)

		assert.Equal(t, http.StatusPermanentRedirect, res.Code)
		assert.Equal(t, "/prefix/swagger-ui", res.Header().Get("Location"))
	})

	t.Run("serves static assets under a prefix", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "http://example.test/prefix/swagger-ui/", nil)
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)

		require.Equal(t, http.StatusOK, res.Code)
		assert.Contains(t, res.Body.String(), "Swagger UI")
	})

	t.Run("serves the patched initializer under a prefix", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "http://example.test/prefix/swagger-ui/swagger-initializer.js", nil)
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)

		require.Equal(t, http.StatusOK, res.Code)
		assert.Contains(t, res.Body.String(), `new URL("../openapi.yml", window.location.href).toString()`)
		assert.NotContains(t, res.Body.String(), "petstore.swagger.io")
	})

	t.Run("serves the UI assets required by the page", func(t *testing.T) {
		for _, asset := range []string{
			"swagger-ui-bundle.js",
			"swagger-ui-standalone-preset.js",
			"swagger-ui.css",
			"oauth2-redirect.js",
		} {
			t.Run(asset, func(t *testing.T) {
				req := httptest.NewRequest(http.MethodHead, "http://example.test/prefix/swagger-ui/"+asset, nil)
				res := httptest.NewRecorder()
				handler.ServeHTTP(res, req)

				assert.Equal(t, http.StatusOK, res.Code)
			})
		}
	})

	t.Run("rejects unsupported methods", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "http://example.test/openapi.yml", nil)
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)

		assert.Equal(t, http.StatusMethodNotAllowed, res.Code)
		assert.Equal(t, "GET, HEAD", res.Header().Get("Allow"))
	})
}

func TestFrameworkPaths(t *testing.T) {
	assert.Equal(t, []string{
		"/openapi.yml",
		"/swaggerui",
		"/swagger-ui",
		"/swagger-ui/*filepath",
	}, GinPaths())

	assert.Equal(t, []string{
		"/openapi.yml",
		"/swaggerui",
		"/swagger-ui",
		"/swagger-ui/*",
	}, FiberPaths())
}
