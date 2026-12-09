// Package observ provides lightweight in-process metrics and
// structured logging setup. A Prometheus exporter lands in M6; the
// counters here already expose everything an operator needs via
// /v1/health.
package observ

import "sync/atomic"

// Counters is a named set of atomic counters.
type Counters struct {
	LedgersIngested atomic.Int64
	UpgradeEvents   atomic.Int64
	WasmBlobsSeen   atomic.Int64
	WebhookSent     atomic.Int64
	WebhookFailed   atomic.Int64
	DiffsComputed   atomic.Int64
	ReconcileStale  atomic.Int64
	HTTPRequests    atomic.Int64
	HTTPServerErrs  atomic.Int64
}

// Global is the process-wide counter set.
var Global Counters

// Snapshot renders all counters as a map (JSON-friendly).
func (c *Counters) Snapshot() map[string]int64 {
	return map[string]int64{
		"ledgers_ingested": c.LedgersIngested.Load(),
		"upgrade_events":   c.UpgradeEvents.Load(),
		"wasm_blobs_seen":  c.WasmBlobsSeen.Load(),
		"webhooks_sent":    c.WebhookSent.Load(),
		"webhooks_failed":  c.WebhookFailed.Load(),
		"diffs_computed":   c.DiffsComputed.Load(),
		"reconcile_stale":  c.ReconcileStale.Load(),
		"http_requests":    c.HTTPRequests.Load(),
		"http_server_errs": c.HTTPServerErrs.Load(),
	}
}
