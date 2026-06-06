package httpserver

import (
	"net"
	"strconv"
	"time"
)

type Option func(*Server)

func Port(port int) Option {
	return func(s *Server) {
		s.server.Addr = net.JoinHostPort("", strconv.Itoa(port))
	}
}

func ReadTimeout(time time.Duration) Option {
	return func(s *Server) {
		s.server.ReadTimeout = time
	}
}

func WriteTimeout(time time.Duration) Option {
	return func(s *Server) {
		s.server.WriteTimeout = time
	}
}

func IdleTimeout(time time.Duration) Option {
	return func(s *Server) {
		s.server.IdleTimeout = time
	}
}

func ShutdownTimeout(time time.Duration) Option {
	return func(s *Server) {
		s.shutdownTimeout = time
	}
}
