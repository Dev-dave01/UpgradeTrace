package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/upgrade-trace/upgradetrace/internal/model"
)

// cmdHistory prints a contract's upgrade timeline.
func cmdHistory(ctx context.Context, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: upgradetrace history <contractId>")
	}
	_, st, _, _, _, err := openAll()
	if err != nil {
		return err
	}
	defer st.Close()
	events, err := st.History(ctx, model.ContractID(args[0]))
	if err != nil {
		return err
	}
	if len(events) == 0 {
		return fmt.Errorf("contract %s not indexed yet; run 'upgradetrace ingest' or 'backfill' first", args[0])
	}
	out, _ := json.MarshalIndent(events, "", "  ")
	fmt.Println(string(out))
	return nil
}

// cmdCurrent prints a contract's current executable.
func cmdCurrent(ctx context.Context, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: upgradetrace current <contractId>")
	}
	_, st, _, _, _, err := openAll()
	if err != nil {
		return err
	}
	defer st.Close()
	c, err := st.GetContract(ctx, model.ContractID(args[0]))
	if err != nil {
		return err
	}
	fmt.Printf("contract      %s\n", c.ContractID)
	fmt.Printf("executable    %s\n", c.Executable.Kind)
	if c.CurrentWasmHash != "" {
		fmt.Printf("wasm hash     %s\n", c.CurrentWasmHash)
	}
	fmt.Printf("deployed      ledger %d\n", c.DeployedLedger)
	if c.LastUpgradedLedger > 0 {
		fmt.Printf("last upgrade  ledger %d\n", c.LastUpgradedLedger)
	}
	return nil
}

// cmdAdopters prints contracts running a wasm hash.
func cmdAdopters(ctx context.Context, args []string) error {
	if len(args) < 1 || len(args) > 2 {
		return fmt.Errorf("usage: upgradetrace adopters <wasmHash> [as_of_ledger]")
	}
	_, st, _, _, _, err := openAll()
	if err != nil {
		return err
	}
	defer st.Close()
	asOf := int64(0)
	if len(args) == 2 {
		if _, err := fmt.Sscan(args[1], &asOf); err != nil {
			return fmt.Errorf("bad as_of_ledger: %w", err)
		}
	}
	adopters, err := st.Adopters(ctx, model.WasmHash(args[0]), asOf)
	if err != nil {
		return err
	}
	if len(adopters) == 0 {
		fmt.Fprintln(os.Stderr, "no adopters indexed for this hash")
		return nil
	}
	for _, a := range adopters {
		fmt.Printf("%s  since ledger %d\n", a.ContractID, a.SinceLedger)
	}
	fmt.Printf("total: %d\n", len(adopters))
	return nil
}

// cmdDiff prints the interface diff of a contract's upgrades, most
// recent by default (--last), or by --ledger.
func cmdDiff(ctx context.Context, args []string) error {
	var contract string
	last := true
	var ledger int64
	pos := 0
	for _, a := range args {
		switch a {
		case "--last":
			last = true
		case "--ledger":
			continue
		default:
			if pos == 0 {
				contract = a
			} else {
				if _, err := fmt.Sscan(a, &ledger); err == nil {
					last = false
				}
			}
			pos++
		}
	}
	if contract == "" {
		return fmt.Errorf("usage: upgradetrace diff <contractId> [--last | --ledger N]")
	}
	cfg, st, svc, _, _, err := openAll()
	if err != nil {
		return err
	}
	defer st.Close()
	_ = cfg
	events, err := st.History(ctx, model.ContractID(contract))
	if err != nil {
		return err
	}
	if len(events) == 0 {
		return fmt.Errorf("no upgrades indexed for %s", contract)
	}
	var ev model.UpgradeEvent
	if last {
		ev = events[len(events)-1]
	} else if ledger > 0 {
		for _, e := range events {
			if e.LedgerSeq == ledger {
				ev = e
				break
			}
		}
		if ev.ID == 0 {
			return fmt.Errorf("no upgrade at ledger %d", ledger)
		}
	} else {
		ev = events[0]
	}
	d := svc.ComputeDiff(ctx, ev)
	out, _ := json.MarshalIndent(map[string]interface{}{
		"upgrade": ev,
		"diff":    d,
	}, "", "  ")
	fmt.Println(string(out))
	return nil
}

// printJSON renders a value for CLI output.
func printJSON(v interface{}) {
	out, _ := json.MarshalIndent(v, "", "  ")
	fmt.Println(string(out))
}
