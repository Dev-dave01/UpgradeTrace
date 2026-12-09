// Package mem provides an in-memory store.Store for tests and for
// single-command lookups that don't warrant a database. Data is
// lost on process exit by design.
package mem

import (
	"context"
	"sort"
	"sync"

	"github.com/upgrade-trace/upgradetrace/internal/ingest"
	"github.com/upgrade-trace/upgradetrace/internal/model"
	"github.com/upgrade-trace/upgradetrace/internal/store"
)

// Store implements store.Store in memory.
type Store struct {
	mu        sync.RWMutex
	contracts map[model.ContractID]model.Contract
	blobs     map[model.WasmHash]model.WasmBlob
	events    []model.UpgradeEvent
	nextID    int64
	watches   []model.Watch
	cursors   map[string]int64
	latest    int64
}

// Open returns an empty store.
func Open() *Store {
	return &Store{
		contracts: map[model.ContractID]model.Contract{},
		blobs:     map[model.WasmHash]model.WasmBlob{},
		cursors:   map[string]int64{},
	}
}

// Close is a no-op.
func (s *Store) Close() error { return nil }

// ApplyFacts mirrors the SQLite semantics: deployments first, then
// upgrade events, then pointer alignment.
func (s *Store) ApplyFacts(ctx context.Context, f ingest.LedgerFacts) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	inserted := 0
	for _, blob := range f.CodeBlobs {
		if _, ok := s.blobs[blob.Hash]; !ok {
			s.blobs[blob.Hash] = model.WasmBlob{
				WasmHash:        blob.Hash,
				SizeBytes:       len(blob.Code),
				FirstSeenLedger: int64(f.LedgerSeq),
			}
		}
	}
	for _, d := range f.Deployments {
		if d.Executable.Kind != model.ExecutableWasm {
			continue
		}
		if _, ok := s.contracts[d.ContractID]; !ok {
			ev := model.UpgradeEvent{
				ID: s.newID(), ContractID: d.ContractID,
				LedgerSeq: int64(f.LedgerSeq), LedgerCloseUnix: f.CloseTime,
				TxHash: d.TxHash, NewWasmHash: d.Executable.Hash,
				NewExecutable: d.Executable, IsDeployment: true,
			}
			s.events = append(s.events, ev)
			inserted++
			s.contracts[d.ContractID] = model.Contract{
				ContractID: d.ContractID, CurrentWasmHash: d.Executable.Hash,
				DeployedLedger: int64(f.LedgerSeq), Executable: d.Executable,
			}
		}
	}
	for _, ip := range f.InstancePointers {
		c, ok := s.contracts[ip.ContractID]
		if !ok {
			if ip.Executable.Kind != model.ExecutableWasm {
				continue
			}
			ev := model.UpgradeEvent{
				ID: s.newID(), ContractID: ip.ContractID,
				LedgerSeq: int64(f.LedgerSeq), LedgerCloseUnix: f.CloseTime,
				NewWasmHash: ip.Executable.Hash, NewExecutable: ip.Executable,
				IsDeployment: true,
			}
			s.events = append(s.events, ev)
			inserted++
			s.contracts[ip.ContractID] = model.Contract{
				ContractID: ip.ContractID, CurrentWasmHash: ip.Executable.Hash,
				DeployedLedger: int64(f.LedgerSeq), Executable: ip.Executable,
			}
			continue
		}
		if ip.Executable.Kind == model.ExecutableWasm && c.Executable.Hash != ip.Executable.Hash {
			c.Executable = ip.Executable
			c.CurrentWasmHash = ip.Executable.Hash
			c.LastUpgradedLedger = int64(f.LedgerSeq)
			s.contracts[ip.ContractID] = c
		}
	}
	for _, u := range f.Upgrades {
		if u.ContractID == "" {
			continue
		}
		dup := false
		for _, e := range s.events {
			if e.ContractID == u.ContractID && e.LedgerSeq == u.LedgerSeq &&
				e.TxHash == u.TxHash && e.NewWasmHash == u.NewWasmHash {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		u.ID = s.newID()
		s.events = append(s.events, u)
		inserted++
		if u.NewWasmHash != "" {
			c := s.contracts[u.ContractID]
			c.ContractID = u.ContractID
			c.CurrentWasmHash = u.NewWasmHash
			c.Executable = u.NewExecutable
			c.LastUpgradedLedger = u.LedgerSeq
			s.contracts[u.ContractID] = c
		}
	}
	if int64(f.LedgerSeq) > s.latest {
		s.latest = int64(f.LedgerSeq)
	}
	return inserted, nil
}

func (s *Store) newID() int64 {
	s.nextID++
	return s.nextID
}

// GetContract returns a contract row.
func (s *Store) GetContract(ctx context.Context, id model.ContractID) (model.Contract, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.contracts[id]
	if !ok {
		return c, store.ErrNotFound
	}
	return c, nil
}

// History returns the timeline oldest-first.
func (s *Store) History(ctx context.Context, id model.ContractID) ([]model.UpgradeEvent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []model.UpgradeEvent
	for _, e := range s.events {
		if e.ContractID == id {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// GetUpgrade returns one event.
func (s *Store) GetUpgrade(ctx context.Context, id int64) (model.UpgradeEvent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, e := range s.events {
		if e.ID == id {
			return e, nil
		}
	}
	return model.UpgradeEvent{}, store.ErrNotFound
}

// UpgradesInLedger returns the events of one ledger.
func (s *Store) UpgradesInLedger(ctx context.Context, ledgerSeq int64) ([]model.UpgradeEvent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []model.UpgradeEvent
	for _, e := range s.events {
		if e.LedgerSeq == ledgerSeq {
			out = append(out, e)
		}
	}
	return out, nil
}

// RecentUpgrades returns the newest window.
func (s *Store) RecentUpgrades(ctx context.Context, withinLedgers int64) ([]model.UpgradeEvent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []model.UpgradeEvent
	for _, e := range s.events {
		if s.latest-e.LedgerSeq <= withinLedgers {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	if len(out) > 500 {
		out = out[:500]
	}
	return out, nil
}

// GetWasmBlob returns blob metadata.
func (s *Store) GetWasmBlob(ctx context.Context, hash model.WasmHash) (model.WasmBlob, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, ok := s.blobs[hash]
	if !ok {
		return b, store.ErrNotFound
	}
	return b, nil
}

// Adopters lists contracts on a hash.
func (s *Store) Adopters(ctx context.Context, hash model.WasmHash, asOfLedger int64) ([]model.Adopter, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if asOfLedger == 0 {
		asOfLedger = s.latest
	}
	var out []model.Adopter
	for id, c := range s.contracts {
		latest := s.latestEventFor(id, asOfLedger)
		if latest == nil {
			continue
		}
		if latest.NewWasmHash == hash && c.CurrentWasmHash != "" {
			out = append(out, model.Adopter{ContractID: id, SinceLedger: latest.LedgerSeq, LastUpgradeID: latest.ID})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ContractID < out[j].ContractID })
	return out, nil
}

func (s *Store) latestEventFor(id model.ContractID, asOf int64) *model.UpgradeEvent {
	var best *model.UpgradeEvent
	for i := range s.events {
		e := &s.events[i]
		if e.ContractID == id && e.LedgerSeq <= asOf && (best == nil || e.LedgerSeq > best.LedgerSeq) {
			best = e
		}
	}
	_ = s.contracts[id]
	return best
}

// AdoptionTimeline samples adopter counts per event ledger.
func (s *Store) AdoptionTimeline(ctx context.Context, hash model.WasmHash) ([]store.CountPoint, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []store.CountPoint
	for _, e := range s.events {
		if e.NewWasmHash != hash {
			continue
		}
		count := int64(0)
		for id := range s.contracts {
			latest := s.latestEventFor(id, e.LedgerSeq)
			if latest != nil && latest.NewWasmHash == hash {
				count++
			}
		}
		out = append(out, store.CountPoint{Ledger: e.LedgerSeq, Timestamp: e.LedgerCloseUnix, Count: count})
	}
	return out, nil
}

// SaveInterfaceDiff stores a diff on an event.
func (s *Store) SaveInterfaceDiff(ctx context.Context, upgradeID int64, d model.InterfaceDiff) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.events {
		if s.events[i].ID == upgradeID {
			diff := d
			s.events[i].InterfaceDiff = &diff
			return nil
		}
	}
	return store.ErrNotFound
}

// UpgradesMissingDiff returns undiffed non-deployment events.
func (s *Store) UpgradesMissingDiff(ctx context.Context, limit int) ([]model.UpgradeEvent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []model.UpgradeEvent
	for _, e := range s.events {
		if e.InterfaceDiff == nil && !e.IsDeployment && e.OldWasmHash != "" {
			out = append(out, e)
			if len(out) >= limit {
				break
			}
		}
	}
	return out, nil
}

// AddWatch registers a subscription.
func (s *Store) AddWatch(ctx context.Context, w model.Watch) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	w.ID = s.nextID
	s.watches = append(s.watches, w)
	return w.ID, nil
}

// RemoveWatch deletes one.
func (s *Store) RemoveWatch(ctx context.Context, id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, w := range s.watches {
		if w.ID == id {
			s.watches = append(s.watches[:i], s.watches[i+1:]...)
			return nil
		}
	}
	return store.ErrNotFound
}

// ListWatches returns all.
func (s *Store) ListWatches(ctx context.Context) ([]model.Watch, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := append([]model.Watch{}, s.watches...)
	return out, nil
}

// WatchMatches returns interested watches.
func (s *Store) WatchMatches(ctx context.Context, ev model.UpgradeEvent) ([]model.Watch, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []model.Watch
	for _, w := range s.watches {
		if w.WatchType == model.WatchTypeContract && w.WatchValue == string(ev.ContractID) {
			out = append(out, w)
		}
		if w.WatchType == model.WatchTypeWasmHash &&
			(w.WatchValue == string(ev.NewWasmHash) || w.WatchValue == string(ev.OldWasmHash)) {
			out = append(out, w)
		}
	}
	return out, nil
}

// GetCursor reads a cursor.
func (s *Store) GetCursor(ctx context.Context, name string) (int64, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cursors[name], nil
}

// SetCursor writes a cursor.
func (s *Store) SetCursor(ctx context.Context, name string, ledger int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cursors[name] = ledger
	return nil
}

// LatestLedger returns the newest applied ledger.
func (s *Store) LatestLedger(ctx context.Context) (int64, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.latest, nil
}

// ContractsCount counts contracts.
func (s *Store) ContractsCount(ctx context.Context) (int64, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return int64(len(s.contracts)), nil
}

// WasmCount counts blobs.
func (s *Store) WasmCount(ctx context.Context) (int64, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return int64(len(s.blobs)), nil
}

// BlobCount is a naming-symmetry alias for WasmCount.
func (s *Store) BlobCount(ctx context.Context) (int64, error) {
	return s.WasmCount(ctx)
}
