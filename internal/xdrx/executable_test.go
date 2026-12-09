package xdrx

import (
	"testing"

	"github.com/stellar/go-stellar-sdk/xdr"

	"github.com/upgrade-trace/upgradetrace/internal/testutil"
)

func TestExecutableFromScValWasm(t *testing.T) {
	ref, err := ExecutableFromScVal(testutil.WasmScVal(testutil.Wasm1))
	if err != nil {
		t.Fatal(err)
	}
	if ref.Kind != "wasm" || string(ref.Hash) != testutil.Wasm1 {
		t.Fatalf("got %+v", ref)
	}
}

func TestExecutableFromScValStellarAsset(t *testing.T) {
	ref, err := ExecutableFromScVal(testutil.StellarAssetScVal())
	if err != nil {
		t.Fatal(err)
	}
	if ref.Kind != "stellar_asset" {
		t.Fatalf("got %+v", ref)
	}
}

func TestExecutableFromScValUnknown(t *testing.T) {
	ref, err := ExecutableFromScVal(xdr.ScVal{Type: xdr.ScValTypeScvVoid})
	if err != nil {
		t.Fatal(err)
	}
	if ref.Kind != "unknown" {
		t.Fatalf("got %+v", ref)
	}
}

func TestExecutableFromScValExternalRef(t *testing.T) {
	v := testutil.ExternalRefScVal(testutil.ContractID(2), "amm.constant")
	ref, err := ExecutableFromScVal(v)
	if err != nil {
		t.Fatal(err)
	}
	if ref.Kind != "external_ref" {
		t.Fatalf("kind: %+v", ref)
	}
	if ref.Owner != testutil.ContractID(2) || ref.Tag != "amm.constant" {
		t.Fatalf("owner/tag: %+v", ref)
	}
}

func TestContractIDRoundTrip(t *testing.T) {
	id := testutil.ContractID(1)
	parsed, err := ParseContractID(id)
	if err != nil {
		t.Fatal(err)
	}
	if back := ContractIDString(parsed); back != id {
		t.Fatalf("round trip mismatch: %s != %s", back, id)
	}
}

func TestMetaRoundTrip(t *testing.T) {
	b := testutil.New(42, 1700000000)
	b.AddUpgradeEvent(testutil.ContractID(7), testutil.Wasm1, testutil.Wasm2)
	meta := b.Meta()
	b64, err := EncodeBase64(&meta)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeLedgerCloseMeta(b64)
	if err != nil {
		t.Fatal(err)
	}
	seq, err := MetaLedgerSeq(decoded)
	if err != nil || seq != 42 {
		t.Fatalf("seq = %d, err = %v", seq, err)
	}
	if _, err := MetaCloseTime(decoded); err != nil {
		t.Fatal(err)
	}
}
