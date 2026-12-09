package diff

import (
	"sort"

	"github.com/upgrade-trace/upgradetrace/internal/model"
)

// Compare computes the structural interface diff between two
// decoded function lists. Both must be non-empty (i.e. both blobs
// had a parsable spec); callers handle the missing-spec case.
func Compare(oldSpec, newSpec []model.FunctionSpec) model.InterfaceDiff {
	d := model.InterfaceDiff{Available: true}
	oldMap := indexByName(oldSpec)
	newMap := indexByName(newSpec)

	for name, nf := range newMap {
		of, ok := oldMap[name]
		if !ok {
			d.Added = append(d.Added, nf)
			continue
		}
		if !sameSignature(of, nf) {
			d.Changed = append(d.Changed, model.SignatureChange{Name: name, Old: of, New: nf})
		}
	}
	for name, of := range oldMap {
		if _, ok := newMap[name]; !ok {
			d.Removed = append(d.Removed, of)
		}
	}
	sort.Slice(d.Added, func(i, j int) bool { return d.Added[i].Name < d.Added[j].Name })
	sort.Slice(d.Removed, func(i, j int) bool { return d.Removed[i].Name < d.Removed[j].Name })
	sort.Slice(d.Changed, func(i, j int) bool { return d.Changed[i].Name < d.Changed[j].Name })
	return d
}

// MissingDiff builds the "unavailable" diff used when either side
// has no parsable spec.
func MissingDiff(reason string) model.InterfaceDiff {
	return model.InterfaceDiff{Available: false, UnavailableReason: reason}
}

func indexByName(fns []model.FunctionSpec) map[string]model.FunctionSpec {
	out := make(map[string]model.FunctionSpec, len(fns))
	for _, f := range fns {
		out[f.Name] = f
	}
	return out
}

func sameSignature(a, b model.FunctionSpec) bool {
	if len(a.Inputs) != len(b.Inputs) || len(a.Outputs) != len(b.Outputs) {
		return false
	}
	for i := range a.Inputs {
		if a.Inputs[i] != b.Inputs[i] {
			return false
		}
	}
	for i := range a.Outputs {
		if a.Outputs[i] != b.Outputs[i] {
			return false
		}
	}
	return true
}

// Empty reports whether an available diff contains no changes at
// all — the "routine upgrade" signal.
func Empty(d model.InterfaceDiff) bool {
	return d.Available && len(d.Added) == 0 && len(d.Removed) == 0 && len(d.Changed) == 0
}
