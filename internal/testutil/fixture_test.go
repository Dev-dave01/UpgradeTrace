package testutil

import (
	"compress/gzip"
	"embed"
	"encoding/base64"
	"io"
	"testing"

	"github.com/stellar/go-stellar-sdk/xdr"

	"github.com/upgrade-trace/upgradetrace/internal/ingest"
	"github.com/upgrade-trace/upgradetrace/internal/model"
	"github.com/upgrade-trace/upgradetrace/internal/xdrx"
)

//go:embed fixtures/*.xdr.gz
var fixtures embed.FS

// FixtureMetas decodes every embedded real-ledger fixture into
// close metadata.
func FixtureMetas(t *testing.T) map[uint32]xdr.LedgerCloseMeta {
	t.Helper()
	out := map[uint32]xdr.LedgerCloseMeta{}
	entries, err := fixtures.ReadDir("fixtures")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		f, err := fixtures.Open("fixtures/" + e.Name())
		if err != nil {
			t.Fatal(err)
		}
		zr, err := gzip.NewReader(f)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := io.ReadAll(zr)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		meta, err := xdrx.DecodeLedgerCloseMeta(base64.StdEncoding.EncodeToString(raw))
		if err != nil {
			t.Fatalf("fixture %s: %v", e.Name(), err)
		}
		seq, err := xdrx.MetaLedgerSeq(meta)
		if err != nil {
			t.Fatal(err)
		}
		out[seq] = meta
	}
	if len(out) == 0 {
		t.Fatal("no fixtures embedded")
	}
	return out
}

// TestRealLedgerFixture runs the full decode → extract pipeline
// over a real captured testnet ledger (6141062) containing live
// executable_update events with ExternalRef executables.
// See docs/adr/012.
func TestRealLedgerFixture(t *testing.T) {
	metas := FixtureMetas(t)
	found := 0
	external := 0
	for _, meta := range metas {
		facts := ingest.ExtractFacts(meta)
		if facts.LedgerSeq == 0 {
			t.Fatal("fixture ledger seq missing")
		}
		for _, u := range facts.Upgrades {
			found++
			if u.ContractID == "" {
				t.Fatalf("upgrade without contract id: %+v", u)
			}
			if u.LedgerSeq <= 0 || u.TxHash == "" {
				t.Fatalf("incomplete upgrade: %+v", u)
			}
			if u.NewExecutable.Kind == model.ExecutableExternalRef {
				external++
				if u.NewExecutable.Owner == "" || u.NewExecutable.Tag == "" {
					t.Fatalf("external ref without owner/tag: %+v", u)
				}
			}
		}
	}
	if found == 0 {
		t.Fatal("real fixture contains no executable_update events; refresh it with scripts/fetch-fixture.sh")
	}
	if external == 0 {
		t.Fatal("expected at least one ExternalRef upgrade in the fixture")
	}
}
