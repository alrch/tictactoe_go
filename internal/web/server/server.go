package server

import (
	"context"
	"log"
	"net/http"
	"tictactoe/internal/config"
	"tictactoe/internal/web/handlers"
	"time"
)

type Server struct {
	httpServer *http.Server
}

// creates new server
func NewServer(handler *handlers.Handler) *Server {
	mux := http.NewServeMux()
	if handler == nil {
		panic("handler is nil")
	}
	setupRoutes(mux, handler) // router
	return &Server{
		httpServer: &http.Server{
			Addr:         config.Addr,
			Handler:      mux,
			ReadTimeout:  config.ReadTimeout * time.Second,
			WriteTimeout: config.WriteTimeout * time.Second,
			IdleTimeout:  config.IdleTimeout * time.Second,
		},
	}
}

func (s *Server) Start(ctx context.Context) error {
	log.Printf("Starting HTTP server on %s", s.httpServer.Addr)
	return s.httpServer.ListenAndServe()
}

// stops server
func (s *Server) Stop(ctx context.Context) error {
	log.Println("Shutting down HTTP server...")
	// Graceful shutdown with timeout
	shutdownCtx, cancel := context.WithTimeout(ctx,
		config.ShutdownTimeout*time.Second)
	defer cancel()

	if err := s.httpServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP shutdown error: %v", err)
		s.httpServer.Close()
		return err
	}

	log.Println("HTTP server stopped")
	return nil
}
