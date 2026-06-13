package server

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/yourusername/api-gateway/internal/proxy"
	"github.com/yourusername/api-gateway/internal/router"
)

// Server is the API Gateway HTTP server.
// It owns the HTTP listener, the router, and the reverse proxy.
type Server struct {
	httpServer *http.Server
	router     *router.Router
	proxy      *proxy.ReverseProxy
}

// New creates a Server bound to the given address (e.g. ":8080").
func New(addr string, r *router.Router, p *proxy.ReverseProxy) *Server {
	s := &Server{
		router: r,
		proxy:  p,
	}

	s.httpServer = &http.Server{
		Addr:         addr,
		Handler:      http.HandlerFunc(s.handle),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	return s
}

// handle is the single HTTP handler for ALL incoming requests.
//
// It is the core gateway loop:
//  1. Receive request
//  2. Match path to a target via the router
//  3. Forward to target via the reverse proxy
//  4. Stream response back to client
func (s *Server) handle(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	target, err := s.router.Match(path)
	if err != nil {
		log.Printf("[server] no route for %s %s: %v", r.Method, path, err)
		http.Error(w, fmt.Sprintf("gateway: %v", err), http.StatusNotFound)
		return
	}

	s.proxy.Forward(w, r, target)
}

// Start begins listening and blocks until the server stops.
func (s *Server) Start() error {
	log.Printf("[server] API Gateway listening on %s", s.httpServer.Addr)
	return s.httpServer.ListenAndServe()
}

// Shutdown gracefully drains in-flight requests within the given timeout.
func (s *Server) Shutdown(ctx context.Context) error {
	log.Println("[server] shutting down gracefully...")
	return s.httpServer.Shutdown(ctx)
}
