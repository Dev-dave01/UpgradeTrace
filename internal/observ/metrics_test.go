package observ

import "testing"

func TestCountersSnapshot(t *testing.T) {
	c := Counters{}
	c.LedgersIngested.Add(3)
	c.DiffsComputed.Add(1)
	snap := c.Snapshot()
	if snap["ledgers_ingested"] != 3 || snap["diffs_computed"] != 1 {
		t.Fatalf("snapshot: %v", snap)
	}
	if _, ok := snap["webhooks_failed"]; !ok {
		t.Fatal("snapshot missing webhook counter")
	}
}

func TestGlobalExists(t *testing.T) {
	Global.UpgradeEvents.Add(0)
	if _, ok := Global.Snapshot()["upgrade_events"]; !ok {
		t.Fatal("global snapshot empty")
	}
}
