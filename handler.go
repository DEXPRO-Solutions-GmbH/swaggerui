package swaggerui

import (
	"embed"
	"fmt"
	"io/fs"
	"net/http"
	"strings"

	"go.yaml.in/yaml/v4"
)

//go:embed dist
var distFs embed.FS

// Handler is responsible for both serving the SwaggerUI and the associated OpenAPI
// spec.
type Handler struct {
	specYML []byte
	FS      http.FileSystem

	middlewares []HandlerMiddleware
}

// NewHandler returns a new Handler based on the given spec. It is expected that
// the given data contains valid YAML.
func NewHandler(specYML []byte, opts ...Option) (*Handler, error) {
	// parse yml spec - this validates that the given string is valid yaml
	var spec Spec
	err := yaml.Unmarshal(specYML, &spec)
	if err != nil {
		return nil, err
	}

	// setup virtual fs for swagger-ui
	subFs, err := fs.Sub(distFs, "dist")
	if err != nil {
		panic(err)
	}

	h := &Handler{
		specYML: specYML,
		FS:      http.FS(subFs),
	}

	for _, opt := range opts {
		opt(h)
	}

	return h, nil
}

// ServeHTTP serves the OpenAPI spec, Swagger UI, or redirect based on the
// request path. It can be mounted directly or adapted by an HTTP framework.
func (handler *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	if _, ok := matchPathSuffix(r.URL.Path, "/openapi.yml"); ok {
		handler.serveSpec(w, r)
		return
	}

	if prefix, ok := matchPathSuffix(r.URL.Path, "/swaggerui"); ok {
		http.Redirect(w, r, prefix+"/swagger-ui", http.StatusPermanentRedirect)
		return
	}

	if prefix, path, ok := matchSwaggerUIPath(r.URL.Path); ok {
		if path == "" {
			http.Redirect(w, r, r.URL.Path+"/", http.StatusMovedPermanently)
			return
		}

		fileServer := http.FileServer(handler.FS)
		http.StripPrefix(prefix+"/swagger-ui", fileServer).ServeHTTP(w, r)
		return
	}

	http.NotFound(w, r)
}

// Option objects used to construct Handler objects.
type Option func(handler *Handler)

// WithOIDC adds a HandlerMiddleware which replaces the OpenIDConnect URL of a given security scheme
// with the given url. This is useful if your API is secured by an OIDC provider and you want
// to make the provider your API trusts configurable.
func WithOIDC(securitySchemeName, oidcURL string) Option {
	return func(handler *Handler) {
		handler.middlewares = append(handler.middlewares, func(_ *http.Request, spec Spec) {
			spec.SetOpenIdConnectUrl(securitySchemeName, oidcURL)
		})
	}
}

// WithAddServerUrls adds a HandlerMiddleware which adds the requests host to the OpenAPI specs
// server list, once with HTTP, once with HTTPS.
//
// This is meant to be used on APIs which could be served under any hostname and where
// you don't want to hardcode the hostname in your spec.
func WithAddServerUrls() Option {
	return func(handler *Handler) {
		mw := newServerURLMiddleware(false)
		handler.middlewares = append(handler.middlewares, mw)
	}
}

// WithReplaceServerUrls is the same as WithAddServerUrls but it will replace all previously
// defined server urls.
func WithReplaceServerUrls() Option {
	return func(handler *Handler) {
		mw := newServerURLMiddleware(true)
		handler.middlewares = append(handler.middlewares, mw)
	}
}

// newServerURLMiddleware returns a new HandlerMiddleware which adds the requests host to the OpenAPI specs.
//
// The replace parameter controls whether the middleware should replace all previously defined server urls or simply add
// to the list.
func newServerURLMiddleware(replace bool) HandlerMiddleware {
	mw := func(r *http.Request, spec Spec) {
		path, _ := matchPathSuffix(r.URL.Path, "/openapi.yml")
		httpsURL := fmt.Sprintf("https://%s%s", r.Host, path)
		httpURL := fmt.Sprintf("http://%s%s", r.Host, path)
		if replace {
			spec.RemoveServerURLs()
		}
		spec.AddServerUrl(httpURL)
		spec.AddServerUrl(httpsURL)
	}
	return mw
}

// WithMiddleware applies the given HandlerMiddleware to every request.
func WithMiddleware(mw HandlerMiddleware) Option {
	return func(handler *Handler) {
		handler.middlewares = append(handler.middlewares, mw)
	}
}

// A HandlerMiddleware can modify the given Spec using information from the
// request.
type HandlerMiddleware func(r *http.Request, spec Spec)

func (handler *Handler) serveSpec(w http.ResponseWriter, r *http.Request) {
	// Note: The spec is unmarshaled from it's yml source on every request.
	// This is on purpose because it allows us to have an unmodified, request-scoped copy of the spec
	// which can be modified based on the incoming request. This also avoids any concurrency issues related to that.
	var spec Spec
	err := yaml.Unmarshal(handler.specYML, &spec)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	for _, middleware := range handler.middlewares {
		middleware(r, spec)
	}

	body, err := yaml.Marshal(spec)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(body)
	}
}

func matchPathSuffix(path, suffix string) (string, bool) {
	if path == suffix {
		return "", true
	}
	if !strings.HasSuffix(path, suffix) {
		return "", false
	}

	index := len(path) - len(suffix)
	return path[:index], true
}

func matchSwaggerUIPath(path string) (prefix, filePath string, ok bool) {
	const mountPath = "/swagger-ui"
	index := strings.LastIndex(path, mountPath)
	for index >= 0 {
		end := index + len(mountPath)
		if end == len(path) || path[end] == '/' {
			return path[:index], path[end:], true
		}
		index = strings.LastIndex(path[:index], mountPath)
	}
	return "", "", false
}
