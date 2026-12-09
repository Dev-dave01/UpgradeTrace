package model

// Watch is one watchlist subscription.
type Watch struct {
	ID         int64     `json:"id"`
	WatchType  WatchType `json:"watch_type"`
	WatchValue string    `json:"watch_value"`
	WebhookURL string    `json:"webhook_url"`
}

type WatchType string

const (
	WatchTypeContract WatchType = "contract"
	WatchTypeWasmHash WatchType = "wasm_hash"
)

// Notification is one webhook payload.
type Notification struct {
	Type        string     `json:"type"` // "upgrade" | "new_adopter"
	ContractID  ContractID `json:"contract_id"`
	WasmHash    WasmHash   `json:"wasm_hash,omitempty"`
	OldWasmHash WasmHash   `json:"old_wasm_hash,omitempty"`
	Ledger      int64      `json:"ledger"`
	TxHash      string     `json:"tx_hash,omitempty"`
	DiffURL     string     `json:"diff_url,omitempty"`
}
