// Command metadump decodes a ledger's close metadata and prints its
// events and entry-change kinds — a debugging aid for extractor
// work. Usage: metadump <base64-meta> (from stdin), or
// metadump -topic <base64-scval> to decode one topic.
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"

	"github.com/stellar/go-stellar-sdk/xdr"
)

func main() {
	if len(os.Args) == 3 && os.Args[1] == "-topic" {
		var v xdr.ScVal
		if err := xdr.SafeUnmarshalBase64(os.Args[2], &v); err != nil {
			panic(err)
		}
		fmt.Printf("%s\n", describe(v))
		return
	}
	raw, err := io.ReadAll(bufio.NewReader(os.Stdin))
	if err != nil {
		panic(err)
	}
	var meta xdr.LedgerCloseMeta
	if err := xdr.SafeUnmarshal(raw, &meta); err != nil {
		panic(err)
	}
	fmt.Println("meta V:", meta.V)
	if meta.V2 != nil {
		for i, trm := range meta.V2.TxProcessing {
			tm := trm.TxApplyProcessing
			fmt.Printf("tx %d hash=%x metaV=%d\n", i, trm.Result.TransactionHash, tm.V)
			switch tm.V {
			case 3:
				if tm.V3.SorobanMeta != nil {
					for j, ev := range tm.V3.SorobanMeta.Events {
						fmt.Printf("  ev[%d] type=%d contract=%v topics=%d\n", j, ev.Type, ev.ContractId, len(ev.Body.V0.Topics))
						for k, t := range ev.Body.V0.Topics {
							fmt.Printf("    topic[%d] type=%d %s\n", k, t.Type, describe(t))
						}
					}
					fmt.Println("  changes before:", len(tm.V3.TxChangesBefore), "ops:", len(tm.V3.Operations), "after:", len(tm.V3.TxChangesAfter))
					for _, op := range tm.V3.Operations {
						for _, ch := range op.Changes {
							fmt.Printf("    opchange type=%d entrytype=%d\n", ch.Type, entryType(ch))
						}
					}
				}
			case 4:
				if tm.V4 != nil {
					fmt.Printf("  txchanges before=%d after=%d\n", len(tm.V4.TxChangesBefore), len(tm.V4.TxChangesAfter))
					for _, ch := range tm.V4.TxChangesBefore {
						fmt.Printf("    before type=%d entrytype=%d\n", ch.Type, entryType(ch))
					}
					for _, ch := range tm.V4.TxChangesAfter {
						fmt.Printf("    after type=%d entrytype=%d\n", ch.Type, entryType(ch))
					}
					for j, op := range tm.V4.Operations {
						for _, ev := range op.Events {
							fmt.Printf("  op[%d] ev type=%d contract=%v topics=%d\n", j, ev.Type, ev.ContractId, len(ev.Body.V0.Topics))
							for k, t := range ev.Body.V0.Topics {
								fmt.Printf("      topic[%d] %s\n", k, describe(t))
							}
						}
						for _, ch := range op.Changes {
							fmt.Printf("    opchange type=%d entrytype=%d\n", ch.Type, entryType(ch))
						}
					}
					for j, te := range tm.V4.Events {
						fmt.Printf("  txev[%d] stage=%d type=%d topics=%d\n", j, te.Stage, te.Event.Type, len(te.Event.Body.V0.Topics))
						for k, t := range te.Event.Body.V0.Topics {
							fmt.Printf("      topic[%d] %s\n", k, describe(t))
						}
					}
					for j, de := range tm.V4.DiagnosticEvents {
						fmt.Printf("  diag[%d] type=%d topics=%d\n", j, de.Event.Type, len(de.Event.Body.V0.Topics))
					}
				}
			}
		}
	}
}

func entryType(ch xdr.LedgerEntryChange) int32 {
	switch ch.Type {
	case xdr.LedgerEntryChangeTypeLedgerEntryRemoved:
		if ch.Removed != nil {
			return int32(ch.Removed.Type)
		}
	case xdr.LedgerEntryChangeTypeLedgerEntryState:
		if ch.State != nil {
			return int32(ch.State.Data.Type)
		}
	case xdr.LedgerEntryChangeTypeLedgerEntryCreated:
		if ch.Created != nil {
			return int32(ch.Created.Data.Type)
		}
	case xdr.LedgerEntryChangeTypeLedgerEntryUpdated:
		if ch.Updated != nil {
			return int32(ch.Updated.Data.Type)
		}
	}
	return -1
}

func describe(v xdr.ScVal) string {
	switch v.Type {
	case xdr.ScValTypeScvSymbol:
		return string(*v.Sym)
	case xdr.ScValTypeScvVec:
		s := "vec["
		for _, e := range *(*xdr.ScVec)(*v.Vec) {
			s += describe(e) + " "
		}
		return s + "]"
	case xdr.ScValTypeScvBytes:
		return fmt.Sprintf("bytes(%x)", []byte(*v.Bytes))
	case xdr.ScValTypeScvU32:
		return fmt.Sprintf("u32(%d)", *v.U32)
	}
	return fmt.Sprintf("type=%d", v.Type)
}
