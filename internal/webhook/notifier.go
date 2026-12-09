package webhook

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/upgrade-trace/upgradetrace/internal/config"
	"github.com/upgrade-trace/upgradetrace/internal/model"
	"github.com/upgrade-trace/upgradetrace/internal/store"
)

// Notifier implements service.Notifier: on each new upgrade event
// it finds matching watchlist entries and delivers notifications.
type Notifier struct {
	Store store.Store
	Cfg   config.Config
	Log   *slog.Logger
	// BaseURL prefixes diff_url in payloads.
	BaseURL string
}

// NotifyUpgrade delivers "upgrade" and "new_adopter" notifications
// for one freshly stored upgrade event.
func (n *Notifier) NotifyUpgrade(ctx context.Context, ev model.UpgradeEvent) error {
	watches, err := n.Store.WatchMatches(ctx, ev)
	if err != nil {
		return fmt.Errorf("match watches: %w", err)
	}
	if len(watches) == 0 {
		return nil
	}
	for _, w := range watches {
		notif := model.Notification{
			ContractID:  ev.ContractID,
			WasmHash:    ev.NewWasmHash,
			OldWasmHash: ev.OldWasmHash,
			Ledger:      ev.LedgerSeq,
			TxHash:      ev.TxHash,
		}
		if n.BaseURL != "" {
			notif.DiffURL = fmt.Sprintf("%s/v1/upgrades/%d/diff", n.BaseURL, ev.ID)
		}
		switch {
		case w.WatchType == model.WatchTypeContract:
			notif.Type = "upgrade"
		case ev.IsDeployment:
			// The watched hash was adopted by a brand-new contract.
			notif.Type = "new_adopter"
		case w.WatchValue == string(ev.NewWasmHash) && ev.OldWasmHash != ev.NewWasmHash:
			notif.Type = "new_adopter"
		default:
			notif.Type = "upgrade"
		}
		d := NewDelivery(w.WebhookURL, n.Cfg.WebhookSecret, n.Cfg.WebhookRetries)
		if err := d.Send(ctx, notif); err != nil {
			n.Log.Error("webhook delivery failed", "url", w.WebhookURL, "err", err)
		}
	}
	return nil
}

// WatchCount reports how many watchlist entries exist.
func (n *Notifier) WatchCount(ctx context.Context) (int, error) {
	ws, err := n.Store.ListWatches(ctx)
	if err != nil {
		return 0, err
	}
	return len(ws), nil
}
