package server

import (
	"fmt"
	"net/http"
)

type Server struct {
	Port int
	App  http.Handler
}

func NewServer(port int, app http.Handler) *Server {
	return &Server{
		Port: port,
		App:  app,
	}
}

func (s *Server) Run() error {
	addr := fmt.Sprintf(":%d", s.Port)

	fmt.Printf("Server running at %s\n", addr)

	return http.ListenAndServe(addr, s.App)
}
