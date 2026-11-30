package server

import "net/http"

// Server serves HTTP on addr.
type Server struct {
	addr    string
	handler http.Handler
}

// New returns a server that serves handler on addr.
func New(addr string, handler http.Handler) *Server {
	return &Server{addr: addr, handler: handler}
}

// Start listens until the process is stopped.
func (s *Server) Start() error {
	return http.ListenAndServe(s.addr, s.handler)
}
