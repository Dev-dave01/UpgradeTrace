package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/upgrade-trace/upgradetrace/internal/api"
	"github.com/upgrade-trace/upgradetrace/internal/model"
)

// cmdServe runs the ingest loop and the REST API until interrupted.
func cmdServe(ctx context.Context, args []string) error {
	cfg, st, svc, rc, log, err := openAll()
	if err != nil {
		return err
	}
	defer st.Close()

	srv := api.New(cfg, st, svc, rc, log)
	httpSrv := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Info("api listening", "addr", cfg.ListenAddr)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("api server failed", "err", err)
		}
	}()

	go func() {
		if err := svc.RunIngest(ctx); err != nil && ctx.Err() == nil {
			log.Error("ingest loop stopped", "err", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return httpSrv.Shutdown(shutdownCtx)
}

// cmdIngest runs one catch-up pass (bounded by max-ledgers).
func cmdIngest(ctx context.Context, args []string) error {
	max := int64(0)
	if len(args) > 0 {
		if _, err := fmt.Sscan(args[0], &max); err != nil {
			return fmt.Errorf("bad max-ledgers: %w", err)
		}
	}
	_, _, svc, _, log, err := openAll()
	if err != nil {
		return err
	}
	done := 0
	for {
		before, err := svc.Store.GetCursor(ctx, "live")
		if err != nil {
			return err
		}
		if err := svc.RunIngestPass(ctx); err != nil {
			return err
		}
		after, err := svc.Store.GetCursor(ctx, "live")
		if err != nil {
			return err
		}
		if after == before {
			break
		}
		done += int(after - before)
		if max > 0 && int64(done) >= max {
			break
		}
		log.Info("ingest", "ledgers", done)
	}
	fmt.Printf("caught up: %d ledgers ingested\n", done)
	return nil
}

// cmdBackfill replays a ledger range from the data lake.
func cmdBackfill(ctx context.Context, args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("usage: upgradetrace backfill <from> <to>")
	}
	var from, to uint32
	if _, err := fmt.Sscan(args[0], &from); err != nil {
		return fmt.Errorf("bad from ledger: %w", err)
	}
	if _, err := fmt.Sscan(args[1], &to); err != nil {
		return fmt.Errorf("bad to ledger: %w", err)
	}
	_, _, svc, _, _, err := openAll()
	if err != nil {
		return err
	}
	if err := svc.RunBackfill(ctx, from, to); err != nil {
		return err
	}
	fmt.Printf("backfill complete: ledgers %d..%d\n", from, to)
	return nil
}

// cmdDoctor reconciles the store against live ledger entries.
func cmdDoctor(ctx context.Context, args []string) error {
	_, st, svc, _, _, err := openAll()
	if err != nil {
		return err
	}
	defer st.Close()
	watches, err := st.ListWatches(ctx)
	if err != nil {
		return err
	}
	var ids []model.ContractID
	for _, w := range watches {
		if w.WatchType == model.WatchTypeContract {
			ids = append(ids, model.ContractID(w.WatchValue))
		}
	}
	if len(ids) == 0 {
		fmt.Println("no watched contracts to reconcile; add one with 'upgradetrace watch'")
		return nil
	}
	res, err := svc.Reconcile(ctx, ids)
	if err != nil {
		return err
	}
	out, _ := json.MarshalIndent(res, "", "  ")
	fmt.Println(string(out))
	return nil
}

// cmdWatch adds (watch) or removes (unwatch) a watchlist entry.
func cmdWatch(ctx context.Context, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: upgradetrace watch <contractId|wasmHash> --webhook URL | upgradetrace unwatch <id>")
	}
	if args[0] == "unwatch" {
		if len(args) != 2 {
			return fmt.Errorf("usage: upgradetrace unwatch <watchId>")
		}
		id, err := strconv.ParseInt(args[1], 10, 64)
		if err != nil {
			return fmt.Errorf("bad watch id: %w", err)
		}
		_, st, _, _, _, err2 := openAll()
		if err2 != nil {
			return err2
		}
		defer st.Close()
		if err := st.RemoveWatch(ctx, id); err != nil {
			return err
		}
		fmt.Printf("watch %d removed\n", id)
		return nil
	}
	value := args[0]
	url := ""
	watchType := model.WatchTypeWasmHash
	if isContractID(value) {
		watchType = model.WatchTypeContract
	}
	for i, a := range args[1:] {
		if a == "--webhook" {
			if i+2 < len(args) {
				url = args[i+2]
			}
			break
		}
	}
	if url == "" {
		return fmt.Errorf("--webhook URL is required")
	}
	_, st, _, _, _, err := openAll()
	if err != nil {
		return err
	}
	defer st.Close()
	id, err := st.AddWatch(ctx, model.Watch{
		WatchType:  watchType,
		WatchValue: value,
		WebhookURL: url,
	})
	if err != nil {
		return err
	}
	fmt.Printf("watch %d created (%s %s -> %s)\n", id, watchType, value, url)
	return nil
}

// isContractID reports whether s looks like a C-strkey.
func isContractID(s string) bool {
	return len(s) == 56 && s[0] == 'C'
}

var _ = os.Exit
