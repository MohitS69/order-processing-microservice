package web

// Endpoint represents a route that can be mapped to a router
type Endpoint interface {
	MapEndpoint()
}
