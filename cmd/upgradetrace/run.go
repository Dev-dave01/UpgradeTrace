package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func usage() {
	fmt.Fprint(os.Stderr, `upgradetrace - upgrade history and shared-code graph for Soroban contracts

Usage:
  upgradetrace serve                            run the ingester + REST API
  upgradetrace history <contractId>             full upgrade timeline (oldest first)
  upgradetrace current <contractId>             current wasm hash and pointers
  upgradetrace adopters <wasmHash> [as_of_ledger]
  upgradetrace diff <contractId> [--last]       interface diff of an upgrade
  upgradetrace watch <contractId|wasmHash> --webhook URL
  upgradetrace unwatch <watchId>
  upgradetrace ingest [max-ledgers]             one-shot catch-up pass
  upgradetrace backfill <from> <to>             replay ledgers from the data lake
  upgradetrace doctor                           reconcile store vs live ledger entries
  upgradetrace version
`)
}

func run(args []string) error {
	if len(args) == 0 {
		usage()
		return fmt.Errorf("no command given")
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	switch args[0] {
	case "serve":
		return cmdServe(ctx, args[1:])
	case "history":
		return cmdHistory(ctx, args[1:])
	case "current":
		return cmdCurrent(ctx, args[1:])
	case "adopters":
		return cmdAdopters(ctx, args[1:])
	case "diff":
		return cmdDiff(ctx, args[1:])
	case "watch", "unwatch":
		return cmdWatch(ctx, args)
	case "ingest":
		return cmdIngest(ctx, args[1:])
	case "backfill":
		return cmdBackfill(ctx, args[1:])
	case "doctor":
		return cmdDoctor(ctx, args[1:])
	case "version":
		fmt.Println("upgradetrace", versionString())
		return nil
	case "help", "-h", "--help":
		usage()
		return nil
	}
	usage()
	return fmt.Errorf("unknown command %q", args[0])
}
