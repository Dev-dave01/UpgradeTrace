// Package config loads UpgradeTrace settings from the environment,
// with sensible defaults for a single-node, single-contract setup.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Network string

const (
	NetworkMainnet   Network = "mainnet"
	NetworkTestnet   Network = "testnet"
	NetworkFuturenet Network = "futurenet"
	NetworkCustom    Network = "custom"
)

// Config is the full runtime configuration for all components.
type Config struct {
	Network Network
	// RPCURL is the Stellar JSON-RPC endpoint used for the live tail
	// and for reconciliation.
	RPCURL string
	// DatastoreType / DatastorePath configure the ledger data lake
	// used for backfill (SEP-54 layout). Empty disables backfill.
	DatastoreType string
	DatastorePath string
	// DatabaseURL is either a "sqlite:" file path or a Postgres URL.
	DatabaseURL string
	// WatchContracts restricts ingestion to these contract IDs.
	// Empty means "every contract" (expensive, network-wide).
	WatchContracts []string
	// DiffWorkerEnabled turns on interface diffing.
	DiffWorkerEnabled bool
	// ListenAddr for the REST API.
	ListenAddr string
	// WebhookSecret signs webhook payloads (HMAC-SHA256).
	WebhookSecret string
	// WebhookRetries is the max delivery attempts per notification.
	WebhookRetries int
	// LogLevel: debug, info, warn, error.
	LogLevel string
}

func DefaultRPC(n Network) string {
	switch n {
	case NetworkMainnet:
		return "https://rpc.mainnet.stellar.fm"
	case NetworkTestnet:
		return "https://soroban-testnet.stellar.org"
	case NetworkFuturenet:
		return "https://rpc-futurenet.stellar-labs.net"
	}
	return ""
}

// DefaultDatastorePath returns the public AWS bucket path for the
// network (SEP-54 v1.1 layout).
func DefaultDatastorePath(n Network) string {
	switch n {
	case NetworkMainnet:
		return "aws-public-blockchain/v1.1/stellar/ledgers/pubnet"
	case NetworkTestnet:
		return "aws-public-blockchain/v1.1/stellar/ledgers/testnet"
	}
	return ""
}

// FromEnv builds a Config from process environment variables.
func FromEnv() (Config, error) {
	network := Network(getenv("NETWORK", "testnet"))
	cfg := Config{
		Network:           network,
		RPCURL:            getenv("RPC_URL", DefaultRPC(network)),
		DatastoreType:     strings.ToUpper(getenv("DATASTORE_TYPE", "")),
		DatastorePath:     getenv("DATASTORE_PATH", DefaultDatastorePath(network)),
		DatabaseURL:       getenv("DATABASE_URL", "sqlite:upgradetrace.db"),
		DiffWorkerEnabled: getenv("DIFF_WORKER_ENABLED", "true") == "true",
		ListenAddr:        getenv("LISTEN_ADDR", ":8080"),
		WebhookSecret:     os.Getenv("WEBHOOK_SECRET"),
		WebhookRetries:    5,
		LogLevel:          getenv("LOG_LEVEL", "info"),
	}
	for _, c := range strings.Split(os.Getenv("WATCH_CONTRACTS"), ",") {
		if c = strings.TrimSpace(c); c != "" {
			cfg.WatchContracts = append(cfg.WatchContracts, c)
		}
	}
	if r := os.Getenv("WEBHOOK_RETRIES"); r != "" {
		v, err := strconv.Atoi(r)
		if err != nil || v < 1 {
			return cfg, fmt.Errorf("WEBHOOK_RETRIES must be a positive integer, got %q", r)
		}
		cfg.WebhookRetries = v
	}
	if cfg.RPCURL == "" {
		return cfg, fmt.Errorf("RPC_URL is required for network %q", network)
	}
	return cfg, nil
}

// Watching reports whether the given contract is inside the watch
// set. An empty watch set means "watch everything".
func (c Config) Watching(id string) bool {
	if len(c.WatchContracts) == 0 {
		return true
	}
	for _, w := range c.WatchContracts {
		if w == id {
			return true
		}
	}
	return false
}

// SQLitePath extracts the file path from a "sqlite:" DatabaseURL.
func (c Config) SQLitePath() string {
	return strings.TrimPrefix(c.DatabaseURL, "sqlite:")
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
