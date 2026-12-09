package model

import "fmt"

// Label renders a one-line human summary of an event, for CLI
// output and webhook logs.
func (e UpgradeEvent) Label() string {
	kind := "upgrade"
	if e.IsDeployment {
		kind = "deployment"
	}
	return fmt.Sprintf("%s %s at ledger %d (%s)", kind, e.ContractID, e.LedgerSeq, e.NewWasmHash)
}

// IsCaughtUp reports whether the ingester is within a ledger or two
// of the network tip.
func (h Health) IsCaughtUp() bool {
	return h.LedgersBehind >= 0 && h.LedgersBehind <= 2
}
