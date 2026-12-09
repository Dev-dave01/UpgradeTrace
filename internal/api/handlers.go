package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/upgrade-trace/upgradetrace/internal/model"
)

// handleHistory implements GET /v1/contracts/{contractId}/history.
func (s *Server) handleHistory(w http.ResponseWriter, r *http.Request) {
	id := model.ContractID(r.PathValue("contractId"))
	if !validateContractID(w, id) {
		return
	}
	events, err := s.Store.History(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if len(events) == 0 {
		if _, err := s.Store.GetContract(r.Context(), id); err != nil {
			if notFound(w, err) {
				return
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"contract_id": id,
		"upgrades":    events,
	})
}

// handleCurrent implements GET /v1/contracts/{contractId}/current.
func (s *Server) handleCurrent(w http.ResponseWriter, r *http.Request) {
	id := model.ContractID(r.PathValue("contractId"))
	if !validateContractID(w, id) {
		return
	}
	c, err := s.Store.GetContract(r.Context(), id)
	if err != nil {
		if notFound(w, err) {
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, c)
}

// handleWasm implements GET /v1/wasm/{wasmHash}.
func (s *Server) handleWasm(w http.ResponseWriter, r *http.Request) {
	hash := model.WasmHash(r.PathValue("wasmHash"))
	if !validateWasmHash(w, hash) {
		return
	}
	b, err := s.Store.GetWasmBlob(r.Context(), hash)
	if err != nil {
		if notFound(w, err) {
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, b)
}

// handleAdopters implements GET /v1/wasm/{wasmHash}/adopters.
// ?as_of_ledger= gives a historical view.
func (s *Server) handleAdopters(w http.ResponseWriter, r *http.Request) {
	hash := model.WasmHash(r.PathValue("wasmHash"))
	if !validateWasmHash(w, hash) {
		return
	}
	asOf := int64(0)
	if v := r.URL.Query().Get("as_of_ledger"); v != "" {
		if n, err := parseInt64(v); err == nil {
			asOf = n
		}
	}
	adopters, err := s.Store.Adopters(r.Context(), hash, asOf)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"wasm_hash":    hash,
		"as_of_ledger": asOf,
		"count":        len(adopters),
		"adopters":     adopters,
	})
}

// handleAdoptionTimeline implements
// GET /v1/wasm/{wasmHash}/adopters/count-over-time.
func (s *Server) handleAdoptionTimeline(w http.ResponseWriter, r *http.Request) {
	hash := model.WasmHash(r.PathValue("wasmHash"))
	if !validateWasmHash(w, hash) {
		return
	}
	points, err := s.Store.AdoptionTimeline(r.Context(), hash)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"wasm_hash": hash,
		"points":    points,
	})
}

// handleRecent implements GET /v1/upgrades/recent?within_ledgers=N.
func (s *Server) handleRecent(w http.ResponseWriter, r *http.Request) {
	within := int64(17280) // ~1 day of ledgers
	if v := r.URL.Query().Get("within_ledgers"); v != "" {
		if n, err := parseInt64(v); err == nil && n > 0 {
			within = n
		}
	}
	events, err := s.Store.RecentUpgrades(r.Context(), within)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"within_ledgers": within,
		"upgrades":       events,
	})
}

// handleDiff implements GET /v1/upgrades/{id}/diff.
func (s *Server) handleDiff(w http.ResponseWriter, r *http.Request) {
	id, err := pathInt64(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid upgrade id")
		return
	}
	ev, err := s.Store.GetUpgrade(r.Context(), id)
	if err != nil {
		if notFound(w, err) {
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	var diffPayload interface{}
	if ev.InterfaceDiff == nil && s.Service != nil {
		d := s.Service.ComputeDiff(r.Context(), ev)
		_ = s.Store.SaveInterfaceDiff(r.Context(), ev.ID, d)
		ev.InterfaceDiff = &d
	}
	if ev.InterfaceDiff != nil {
		diffPayload = ev.InterfaceDiff
	} else {
		diffPayload = model.InterfaceDiff{Available: false,
			UnavailableReason: "diff not computed yet"}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"upgrade": ev,
		"diff":    diffPayload,
	})
}

// handleAddWatch implements POST /v1/watchlist.
func (s *Server) handleAddWatch(w http.ResponseWriter, r *http.Request) {
	var in struct {
		WatchType  string `json:"watch_type"`
		WatchValue string `json:"watch_value"`
		WebhookURL string `json:"webhook_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if in.WatchType != string(model.WatchTypeContract) && in.WatchType != string(model.WatchTypeWasmHash) {
		writeError(w, http.StatusBadRequest, "watch_type must be 'contract' or 'wasm_hash'")
		return
	}
	if in.WatchValue == "" || in.WebhookURL == "" {
		writeError(w, http.StatusBadRequest, "watch_value and webhook_url are required")
		return
	}
	id, err := s.Store.AddWatch(r.Context(), model.Watch{
		WatchType:  model.WatchType(in.WatchType),
		WatchValue: in.WatchValue,
		WebhookURL: in.WebhookURL,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, model.Watch{ID: id,
		WatchType: model.WatchType(in.WatchType), WatchValue: in.WatchValue, WebhookURL: in.WebhookURL})
}

// handleListWatches implements GET /v1/watchlist.
func (s *Server) handleListWatches(w http.ResponseWriter, r *http.Request) {
	ws, err := s.Store.ListWatches(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"watches": ws})
}

// handleDeleteWatch implements DELETE /v1/watchlist/{id}.
func (s *Server) handleDeleteWatch(w http.ResponseWriter, r *http.Request) {
	id, err := pathInt64(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid watch id")
		return
	}
	if err := s.Store.RemoveWatch(r.Context(), id); err != nil {
		if notFound(w, err) {
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func parseInt64(s string) (int64, error) {
	var n int64
	_, err := fmt.Sscan(s, &n)
	return n, err
}

// validWatchValue checks the watch_value matches its type: a
// C-strkey for contract watches, a 64-hex hash for wasm watches.
func validWatchValue(watchType, value string) bool {
	switch watchType {
	case string(model.WatchTypeContract):
		return len(value) == 56 && value[0] == 'C'
	case string(model.WatchTypeWasmHash):
		return len(value) == 64
	}
	return false
}
