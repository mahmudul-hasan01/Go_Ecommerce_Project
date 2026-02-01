package middleware

import (
	"fmt"
	"net/http"
)

// Middleware definition
type Middleware func(http.Handler) http.Handler

// Manager holds global middlewares
type Manager struct {
	GlobalMiddlewares []Middleware
}

// NewManager creates a new middleware manager
func NewManager() *Manager {
	return &Manager{
		GlobalMiddlewares: []Middleware{},
	}
}

// Use registers a global middleware
func (m *Manager) Use(mw Middleware) {
	m.GlobalMiddlewares = append(m.GlobalMiddlewares, mw)
}

// With applies global + route middlewares using range loop
func (m *Manager) With(
	handler http.Handler,
	middlewares ...Middleware,
) http.Handler {

	// Apply global middlewares
	for i, mw := range m.GlobalMiddlewares {
		fmt.Println("Applying global middleware:", i+1)
		handler = mw(handler)
	}

	// Apply route-specific middlewares
	for _, mw := range middlewares {
		// fmt.Println("Applying route middleware:", i+1)
		handler = mw(handler)
	}

	return handler
}
