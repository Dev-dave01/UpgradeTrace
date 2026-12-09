package diff

import (
	"bytes"
	"strconv"

	"github.com/stellar/go-stellar-sdk/xdr"

	"github.com/upgrade-trace/upgradetrace/internal/model"
)

// SpecSectionName is the custom section emitted by soroban-sdk.
const SpecSectionName = "contractspecv0"

// ExtractSpec finds the contractspecv0 section in a WASM blob and
// decodes its back-to-back XDR SCSpecEntry stream into function
// signatures. Returns ok=false when the section is absent or
// unparsable; the caller records the reason in the blob row.
func ExtractSpec(wasm []byte) (fns []model.FunctionSpec, ok bool, reason string) {
	raw, err := CustomSection(wasm, SpecSectionName)
	if err != nil {
		return nil, false, "contractspecv0 section not present"
	}
	return ParseSpecEntries(raw)
}

// ParseSpecEntries decodes a stream of concatenated SCSpecEntry.
func ParseSpecEntries(raw []byte) (fns []model.FunctionSpec, ok bool, reason string) {
	r := bytes.NewReader(raw)
	for r.Len() > 0 {
		var entry xdr.ScSpecEntry
		n, err := xdr.Unmarshal(r, &entry)
		if err != nil {
			if len(fns) == 0 {
				return nil, false, "contractspecv0 section unparsable"
			}
			// Tolerate trailing garbage after at least one entry.
			return fns, true, ""
		}
		if n == 0 {
			break
		}
		if f := specEntryToFunction(entry); f != nil {
			fns = append(fns, *f)
		}
	}
	return fns, true, ""
}

func specEntryToFunction(e xdr.ScSpecEntry) *model.FunctionSpec {
	if e.FunctionV0 == nil {
		return nil
	}
	fn := &model.FunctionSpec{
		Name: string(e.FunctionV0.Name),
		Doc:  e.FunctionV0.Doc,
	}
	for _, in := range e.FunctionV0.Inputs {
		fn.Inputs = append(fn.Inputs, model.Param{
			Name: in.Name,
			Type: RenderType(in.Type),
		})
	}
	for _, out := range e.FunctionV0.Outputs {
		fn.Outputs = append(fn.Outputs, RenderType(out))
	}
	return fn
}

// RenderType renders an ScSpecTypeDef as a compact type string,
// e.g. "u32", "Vec<Symbol>", "Option<Map<Udt<Asset>, I128>>".
func RenderType(t xdr.ScSpecTypeDef) string {
	switch t.Type {
	case xdr.ScSpecTypeScSpecTypeVal:
		return "Val"
	case xdr.ScSpecTypeScSpecTypeBool:
		return "bool"
	case xdr.ScSpecTypeScSpecTypeVoid:
		return "void"
	case xdr.ScSpecTypeScSpecTypeError:
		return "error"
	case xdr.ScSpecTypeScSpecTypeU32:
		return "u32"
	case xdr.ScSpecTypeScSpecTypeI32:
		return "i32"
	case xdr.ScSpecTypeScSpecTypeU64:
		return "u64"
	case xdr.ScSpecTypeScSpecTypeI64:
		return "i64"
	case xdr.ScSpecTypeScSpecTypeTimepoint:
		return "timepoint"
	case xdr.ScSpecTypeScSpecTypeDuration:
		return "duration"
	case xdr.ScSpecTypeScSpecTypeU128:
		return "u128"
	case xdr.ScSpecTypeScSpecTypeI128:
		return "i128"
	case xdr.ScSpecTypeScSpecTypeU256:
		return "u256"
	case xdr.ScSpecTypeScSpecTypeI256:
		return "i256"
	case xdr.ScSpecTypeScSpecTypeBytes:
		return "Bytes"
	case xdr.ScSpecTypeScSpecTypeString:
		return "String"
	case xdr.ScSpecTypeScSpecTypeSymbol:
		return "Symbol"
	case xdr.ScSpecTypeScSpecTypeAddress:
		return "Address"
	case xdr.ScSpecTypeScSpecTypeMuxedAddress:
		return "MuxedAddress"
	case xdr.ScSpecTypeScSpecTypeOption:
		if t.Option != nil {
			return "Option<" + RenderType(t.Option.ValueType) + ">"
		}
		return "Option<?>"
	case xdr.ScSpecTypeScSpecTypeResult:
		if t.Result != nil {
			return "Result<" + RenderType(t.Result.OkType) + ", " + RenderType(t.Result.ErrorType) + ">"
		}
		return "Result<?, ?>"
	case xdr.ScSpecTypeScSpecTypeVec:
		if t.Vec != nil {
			return "Vec<" + RenderType(t.Vec.ElementType) + ">"
		}
		return "Vec<?>"
	case xdr.ScSpecTypeScSpecTypeMap:
		if t.Map != nil {
			return "Map<" + RenderType(t.Map.KeyType) + ", " + RenderType(t.Map.ValueType) + ">"
		}
		return "Map<?, ?>"
	case xdr.ScSpecTypeScSpecTypeTuple:
		if t.Tuple != nil {
			s := "Tuple<"
			for i, vt := range t.Tuple.ValueTypes {
				if i > 0 {
					s += ", "
				}
				s += RenderType(vt)
			}
			return s + ">"
		}
		return "Tuple<?>"
	case xdr.ScSpecTypeScSpecTypeBytesN:
		if t.BytesN != nil {
			return "BytesN<" + strconv.FormatUint(uint64(t.BytesN.N), 10) + ">"
		}
		return "BytesN<?>"
	case xdr.ScSpecTypeScSpecTypeUdt:
		if t.Udt != nil {
			return t.Udt.Name
		}
		return "Udt<?>"
	}
	return "unknown"
}
