package server

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"sync"

	"ue-metrics-collector-5g/internal/domain"

	"github.com/gorilla/websocket"
)

// Server handles HTTP requests and WebSocket connections for metric data.
type Server struct {
	port      string
	repo      RepoReader
	broadcast <-chan domain.ProcessedMetric
	logger    *slog.Logger
	clients   map[*websocket.Conn]bool
	clientsMu sync.Mutex
	upgrader  websocket.Upgrader
}

// RepoReader defines the interface for reading stored metrics.
type RepoReader interface {
	GetAll() []domain.ProcessedMetric
}

// NewServer creates a new HTTP server instance with the specified port, repository, broadcast channel, and logger.
func NewServer(port string, repo RepoReader, broadcast <-chan domain.ProcessedMetric, logger *slog.Logger) *Server {
	return &Server{
		port:      port,
		repo:      repo,
		broadcast: broadcast,
		logger:    logger,
		clients:   make(map[*websocket.Conn]bool),
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true }, // Allow CORS
		},
	}
}

// Start initializes and starts the HTTP server with API endpoints and WebSocket functionality.
// It runs in a separate goroutine and handles context cancellation.
func (s *Server) Start(ctx context.Context, wg *sync.WaitGroup) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/history", s.handleHistory)
	mux.HandleFunc("/ws", s.handleWS)

	srv := &http.Server{
		Addr:    ":" + s.port,
		Handler: mux,
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		s.logger.Info("Starting Web Server", "url", "http://localhost:"+s.port)
		go srv.ListenAndServe()
		<-ctx.Done()
		srv.Shutdown(context.Background())
	}()

	wg.Add(1)
	go s.broadcaster(ctx, wg)
}

// handleHistory handles requests to the /api/history endpoint, returning all stored metrics.
func (s *Server) handleHistory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s.repo.GetAll())
}

// handleWS handles WebSocket upgrade requests to the /ws endpoint.
func (s *Server) handleWS(w http.ResponseWriter, r *http.Request) {
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		s.logger.Error("WS upgrade error", "err", err)
		return
	}
	s.clientsMu.Lock()
	s.clients[conn] = true
	s.clientsMu.Unlock()
}

// broadcaster continuously reads metrics from the broadcast channel and sends them to all connected WebSocket clients.
func (s *Server) broadcaster(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case metric := <-s.broadcast:
			s.clientsMu.Lock()
			for client := range s.clients {
				if err := client.WriteJSON(metric); err != nil {
					client.Close()
					delete(s.clients, client)
				}
			}
			s.clientsMu.Unlock()
		}
	}
}
