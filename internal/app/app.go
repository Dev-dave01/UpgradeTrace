// Package app assembles the long-running UpgradeTrace process
// (ingester, diff worker, API, webhook feed) from configuration.
// It exists so both the CLI's `serve` command and tests share one
// wiring path.
package app

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/upgrade-trace/upgradetrace/internal/api"
	"github.com/upgrade-trace/upgradetrace/internal/config"
	"github.com/upgrade-trace/upgradetrace/internal/rpc"
	"github.com/upgrade-trace/upgradetrace/internal/service"
	"github.com/upgrade-trace/upgradetrace/internal/store"
	sqlite "github.com/upgrade-trace/upgradetrace/internal/store/sqlite"
	"github.com/upgrade-trace/upgradetrace/internal/version"
	"github.com/upgrade-trace/upgradetrace/internal/webhook"
)

// App holds every component of a running instance.
type App struct {
	Cfg     config.Config
	Store   store.Store
	Service *service.Service
	API     *api.Server
	RPC     *rpc.Client
	Log     *slog.Logger
}

// New wires all components. Call Close when done.
func New(cfg config.Config, log *slog.Logger) (*App, error) {
	st, err := sqlite.Open(cfg.SQLitePath())
	if err != nil {
		return nil, err
	}
	rc := rpc.New(cfg.RPCURL)
	lake, err := service.LakeFor(cfg.DatastoreType, cfg.DatastorePath)
	if err != nil {
		st.Close()
		return nil, err
	}
	svc := &service.Service{
		Cfg:   cfg,
		Store: st,
		RPC:   rc,
		Log:   log,
		Notifiers: []service.Notifier{&webhook.Notifier{
			Store:   st,
			Cfg:     cfg,
			Log:     log,
			BaseURL: publicBaseURL(cfg),
		}},
		Lake: lake,
	}
	apiSrv := api.New(cfg, st, svc, rc, log)
	return &App{Cfg: cfg, Store: st, Service: svc, API: apiSrv, RPC: rc, Log: log}, nil
}

// publicBaseURL guesses the API's externally visible URL for
// diff_url fields in webhook payloads.
func publicBaseURL(cfg config.Config) string {
	return "http://localhost" + cfg.ListenAddr
}

// HTTPServer builds the API's http.Server.
func (a *App) HTTPServer() *http.Server {
	return &http.Server{
		Addr:              a.Cfg.ListenAddr,
		Handler:           a.API.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
}

// Run starts the ingest loop and blocks until ctx is cancelled.
func (a *App) Run(ctx context.Context) error {
	a.Log.Info("starting upgradetrace",
		"version", version.Version,
		"network", a.Cfg.Network,
		"rpc", a.Cfg.RPCURL)
	return a.Service.RunIngest(ctx)
}

// Close tears down the store.
func (a *App) Close() error {
	return a.Store.Close()
}
