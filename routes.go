package swaggerui

// GinPaths returns the routes that should be registered for a Gin adapter.
func GinPaths() []string {
	return []string{
		"/openapi.yml",
		"/swaggerui",
		"/swagger-ui",
		"/swagger-ui/*filepath",
	}
}

// FiberPaths returns the routes that should be registered for a Fiber adapter.
func FiberPaths() []string {
	return []string{
		"/openapi.yml",
		"/swaggerui",
		"/swagger-ui",
		"/swagger-ui/*",
	}
}
