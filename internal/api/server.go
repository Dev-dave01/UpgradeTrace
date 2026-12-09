// Package api serves the UpgradeTrace REST API.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/upgrade-trace/upgradetrace/internal/config"
	"github.com/upgrade-trace/upgradetrace/internal/model"
	"github.com/upgrade-trace/upgradetrace/internal/rpc"
	"github.com/upgrade-trace/upgradetrace/internal/service"
	"github.com/upgrade-trace/upgradetrace/internal/store"
	"github.com/upgrade-trace/upgradetrace/internal/version"
)

// Server wires handlers to the store and service.
type Server struct {
	Store   store.Store
	Service *service.Service
	RPC     *rpc.Client
	Cfg     config.Config
	Log     *slog.Logger
	mux     *http.ServeMux
}

// New builds the server and its routes.
func New(cfg config.Config, st store.Store, svc *service.Service, rc *rpc.Client, log *slog.Logger) *Server {
	s := &Server{
		Store:   st,
		Service: svc,
		RPC:     rc,
		Cfg:     cfg,
		Log:     log,
		mux:     http.NewServeMux(),
	}
	s.routes()
	return s
}

// Handler returns the HTTP handler (logging, metrics, and panic
// recovery middleware).
func (s *Server) Handler() http.Handler {
	return s.withLogging(recoverMiddleware(metricsMiddleware(s.mux)))
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /v1/health", s.handleHealth)
	s.mux.HandleFunc("GET /v1/contracts/{contractId}/history", s.handleHistory)
	s.mux.HandleFunc("GET /v1/contracts/{contractId}/current", s.handleCurrent)
	s.mux.HandleFunc("GET /v1/wasm/{wasmHash}/adopters", s.handleAdopters)
	s.mux.HandleFunc("GET /v1/wasm/{wasmHash}/adopters/count-over-time", s.handleAdoptionTimeline)
	s.mux.HandleFunc("GET /v1/wasm/{wasmHash}", s.handleWasm)
	s.mux.HandleFunc("GET /v1/upgrades/recent", s.handleRecent)
	s.mux.HandleFunc("GET /v1/upgrades/{id}/diff", s.handleDiff)
	s.mux.HandleFunc("POST /v1/watchlist", s.handleAddWatch)
	s.mux.HandleFunc("GET /v1/watchlist", s.handleListWatches)
	s.mux.HandleFunc("DELETE /v1/watchlist/{id}", s.handleDeleteWatch)
}

func (s *Server) withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		s.Log.Debug("request", "method", r.Method, "path", r.URL.Path)
	})
}

// writeJSON renders a JSON response.
func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeError renders a JSON error envelope.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// handleHealth implements GET /v1/health.
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	latest, _ := s.Store.LatestLedger(ctx)
	health := model.Health{
		Network:              string(s.Cfg.Network),
		LatestIngestedLedger: latest,
		Version:              version.Version,
		BackfillCursorLedger: cursorOr(ctx, s.Store, "backfill"),
	}
	if s.RPC != nil {
		if net, err := s.RPC.GetLatestLedger(ctx); err == nil {
			health.NetworkLatestLedger = int64(net)
			health.LedgersBehind = int64(net) - latest
		}
	}
	if n, err := s.Store.ContractsCount(ctx); err == nil {
		_ = n
	}
	writeJSON(w, http.StatusOK, health)
}

func cursorOr(ctx context.Context, st store.Store, name string) int64 {
	v, err := st.GetCursor(ctx, name)
	if err != nil {
		return 0
	}
	return v
}

// notFound maps store.ErrNotFound to 404s.
func notFound(w http.ResponseWriter, err error) bool {
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not found")
		return true
	}
	return false
}

func pathInt64(r *http.Request, name string) (int64, error) {
	return strconv.ParseInt(r.PathValue(name), 10, 64)
}

// Routes lists the registered route patterns, for smoke tests and
// operator reference.
func (s *Server) Routes() []string {
	return []string{
		"GET /v1/health",
		"GET /v1/contracts/{contractId}/history",
		"GET /v1/contracts/{contractId}/current",
		"GET /v1/wasm/{wasmHash}",
		"GET /v1/wasm/{wasmHash}/adopters",
		"GET /v1/wasm/{wasmHash}/adopters/count-over-time",
		"GET /v1/upgrades/recent",
		"GET /v1/upgrades/{id}/diff",
		"POST /v1/watchlist",
		"GET /v1/watchlist",
		"DELETE /v1/watchlist/{id}",
	}
}
