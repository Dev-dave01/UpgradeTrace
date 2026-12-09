package config

import "testing"

func TestDefaults(t *testing.T) {
	t.Setenv("NETWORK", "testnet")
	t.Setenv("RPC_URL", "")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("WATCH_CONTRACTS", "")
	cfg, err := FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Network != NetworkTestnet {
		t.Fatalf("network: %s", cfg.Network)
	}
	if cfg.RPCURL != "https://soroban-testnet.stellar.org" {
		t.Fatalf("rpc: %s", cfg.RPCURL)
	}
	if cfg.DatabaseURL != "sqlite:upgradetrace.db" {
		t.Fatalf("db: %s", cfg.DatabaseURL)
	}
	if cfg.SQLitePath() != "upgradetrace.db" {
		t.Fatalf("sqlite path: %s", cfg.SQLitePath())
	}
	if !cfg.DiffWorkerEnabled {
		t.Fatal("diff worker should default on")
	}
}

func TestWatchContracts(t *testing.T) {
	cfg := Config{WatchContracts: []string{"C1", "C2"}}
	if !cfg.Watching("C1") || cfg.Watching("C3") {
		t.Fatal("watch set filter broken")
	}
	empty := Config{}
	if !empty.Watching("anything") {
		t.Fatal("empty watch set must watch everything")
	}
}

func TestDefaultDatastore(t *testing.T) {
	if got := DefaultDatastorePath(NetworkMainnet); got == "" {
		t.Fatal("mainnet path should be set")
	}
	if DefaultRPC(NetworkTestnet) == "" {
		t.Fatal("testnet rpc default missing")
	}
}
