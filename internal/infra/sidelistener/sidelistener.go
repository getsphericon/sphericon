// Package sidelistener is an HTTP listener the application binds before it serves: the public
// listener, the opt-in metrics listener beside it (ADR 0018) and the internal listener of the Staff
// member's service endpoints (ADR 0026) are each one. A side listener's network boundary is its
// control, so it binds only when an address is configured, and a bind failure is fatal.
package sidelistener

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"
)

// Server serves one handler on its own address. Listen binds the address up front so
// a bind failure is synchronous; Serve then accepts until Shutdown. A nil *Server
// means the listener is disabled: every method is a no-op on it.
type Server struct {
	name string
	srv  *http.Server
	ln   net.Listener
}

// Option adjusts a Server before it is built.
type Option func(*Server)

// WithTimeouts bounds how long a connection may spend reading a whole request and
// sitting idle between requests. Without it only the header read is bounded, which
// suits the metrics scrape but leaves a service endpoint open to a stalled body.
func WithTimeouts(read, idle time.Duration) Option {
	return func(s *Server) {
		s.srv.ReadTimeout = read
		s.srv.IdleTimeout = idle
	}
}

// WithListener serves on a listener the caller already opened (a free port, say) instead of
// binding addr; the Server owns it from then on, and Shutdown closes it.
func WithListener(ln net.Listener) Option {
	return func(s *Server) { s.ln = ln }
}

// New builds a server named name (for errors) that serves handler on addr (host:port).
func New(name, addr string, handler http.Handler, opts ...Option) *Server {
	s := &Server{name: name, srv: &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// Handler is the handler the server serves, for a caller that sends it requests in memory.
func (s *Server) Handler() http.Handler {
	if s == nil {
		return nil
	}
	return s.srv.Handler
}

// Listen binds the configured address; a server given its listener (WithListener) is bound
// already.
func (s *Server) Listen(ctx context.Context) error {
	if s == nil || s.ln != nil {
		return nil
	}
	ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", s.srv.Addr)
	if err != nil {
		return fmt.Errorf("bind %s listener %s: %w", s.name, s.srv.Addr, err)
	}
	s.ln = ln
	return nil
}

// Addr is the bound address (after Listen), useful with an ephemeral port. It is
// empty before Listen.
func (s *Server) Addr() string {
	if s == nil || s.ln == nil {
		return ""
	}
	return s.ln.Addr().String()
}

// Serve serves on the bound listener and returns nil after a graceful Shutdown.
func (s *Server) Serve() error {
	if s == nil {
		return nil
	}
	if err := s.srv.Serve(s.ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve %s listener: %w", s.name, err)
	}
	return nil
}

// Shutdown gracefully stops the server and closes its listener, which a server that never
// served still holds.
func (s *Server) Shutdown(ctx context.Context) error {
	if s == nil {
		return nil
	}
	err := s.srv.Shutdown(ctx)
	if s.ln != nil {
		if cerr := s.ln.Close(); cerr != nil && !errors.Is(cerr, net.ErrClosed) {
			err = errors.Join(err, cerr)
		}
	}
	return err
}
