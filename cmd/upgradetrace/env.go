package main

import (
	"log/slog"
	"os"

	"github.com/upgrade-trace/upgradetrace/internal/config"
	"github.com/upgrade-trace/upgradetrace/internal/rpc"
	"github.com/upgrade-trace/upgradetrace/internal/service"
	"github.com/upgrade-trace/upgradetrace/internal/store"
	sqlite "github.com/upgrade-trace/upgradetrace/internal/store/sqlite"
	"github.com/upgrade-trace/upgradetrace/internal/version"
	"github.com/upgrade-trace/upgradetrace/internal/webhook"
)

// loadEnvFile reads a .env file into the process environment
// (without overriding existing variables), so single-binary users
// get the same config story as docker compose.
func loadEnvFile(path string) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var key string
	for _, line := range splitLines(string(raw)) {
		line = trimSpace(line)
		if line == "" || line[0] == '#' {
			continue
		}
		if i := indexByte(line, '='); i >= 0 {
			key = trimSpace(line[:i])
			val := trimSpace(line[i+1:])
			val = trimQuotes(val)
			if os.Getenv(key) == "" {
				os.Setenv(key, val)
			}
		}
	}
}

func splitLines(s string) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	out = append(out, s[start:])
	return out
}

func trimSpace(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\t' || s[0] == '\r') {
		s = s[1:]
	}
	for len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\t' || s[len(s)-1] == '\r') {
		s = s[:len(s)-1]
	}
	return s
}

func indexByte(s string, b byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == b {
			return i
		}
	}
	return -1
}

func trimQuotes(s string) string {
	if len(s) >= 2 && (s[0] == '"' || s[0] == '\'') && s[len(s)-1] == s[0] {
		return s[1 : len(s)-1]
	}
	return s
}

func versionString() string { return version.Version }

// openAll builds the config, store, and service from the
// environment. Every command shares it.
func openAll() (config.Config, store.Store, *service.Service, *rpc.Client, *slog.Logger, error) {
	loadEnvFile(".env")
	cfg, err := config.FromEnv()
	if err != nil {
		return cfg, nil, nil, nil, nil, err
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	st, err := sqlite.Open(cfg.SQLitePath())
	if err != nil {
		return cfg, nil, nil, nil, log, err
	}
	rc := rpc.New(cfg.RPCURL)
	lake, err := service.LakeFor(cfg.DatastoreType, cfg.DatastorePath)
	if err != nil {
		return cfg, nil, nil, nil, log, err
	}
	svc := &service.Service{
		Cfg:   cfg,
		Store: st,
		RPC:   rc,
		Log:   log,
		Notifiers: []service.Notifier{&webhook.Notifier{
			Store: st,
			Cfg:   cfg,
			Log:   log,
		}},
		Lake: lake,
	}
	return cfg, st, svc, rc, log, nil
}
