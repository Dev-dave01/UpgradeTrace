package rpc

import (
	"context"
	"fmt"
)

// Ledger is one entry of getLedgers results.
type Ledger struct {
	Sequence        int    `json:"sequence"`
	LedgerCloseTime string `json:"ledgerCloseTime"`
	// XDR is the base64 LedgerCloseMeta for protocol >= 31.
	XDR string `json:"metadataXdr"`
}

// GetLedgersResult is the getLedgers response payload.
type GetLedgersResult struct {
	Ledgers      []Ledger `json:"ledgers"`
	LatestLedger int      `json:"latestLedger"`
	Cursor       string   `json:"cursor"`
}

// GetLedgers fetches a window of closed ledgers ending at
// startingSeq + limit - 1.
func (c *Client) GetLedgers(ctx context.Context, startingSeq uint32, limit uint32) (GetLedgersResult, error) {
	var res GetLedgersResult
	err := c.call(ctx, "getLedgers", map[string]interface{}{
		"startLedger": startingSeq,
		"limit":       limit,
	}, &res)
	return res, err
}

// LedgerResult is one getLedger result.
type LedgerResult struct {
	Sequence int    `json:"sequence"`
	XDR      string `json:"xdr"`
}

// GetLedger fetches a single ledger's close metadata via
// getLedgers (the single-ledger method does not exist in Stellar
// RPC; the plural method with a window is the documented path).
func (c *Client) GetLedger(ctx context.Context, seq uint32) (LedgerResult, error) {
	res, err := c.GetLedgers(ctx, seq, 1)
	if err != nil {
		return LedgerResult{}, err
	}
	if len(res.Ledgers) == 0 {
		return LedgerResult{}, fmt.Errorf("no ledger %d in response", seq)
	}
	l := res.Ledgers[0]
	return LedgerResult{Sequence: l.Sequence, XDR: l.XDR}, nil
}

// GetLatestLedger returns the network's latest closed ledger.
func (c *Client) GetLatestLedger(ctx context.Context) (int, error) {
	var res struct {
		Sequence int `json:"sequence"`
	}
	if err := c.call(ctx, "getLatestLedger", nil, &res); err != nil {
		return 0, err
	}
	return res.Sequence, nil
}

// LedgerEntry is one getLedgerEntries result entry.
type LedgerEntry struct {
	Key                   string `json:"key"`
	XDR                   string `json:"xdr"`
	LastModifiedLedgerSeq int    `json:"lastModifiedLedgerSeq"`
}

// GetLedgerEntriesResult is the getLedgerEntries response payload.
type GetLedgerEntriesResult struct {
	Entries      []LedgerEntry `json:"entries"`
	LatestLedger int           `json:"latestLedger"`
}

// GetLedgerEntries fetches up to 200 ledger entries by base64
// LedgerKey XDR.
func (c *Client) GetLedgerEntries(ctx context.Context, keys []string) (GetLedgerEntriesResult, error) {
	var res GetLedgerEntriesResult
	if len(keys) == 0 {
		return res, nil
	}
	if len(keys) > 200 {
		keys = keys[:200]
	}
	err := c.call(ctx, "getLedgerEntries", map[string]interface{}{
		"keys": keys,
	}, &res)
	return res, err
}

// Event is one getEvents result entry (cross-check source only).
type Event struct {
	Type          string   `json:"type"`
	Ledger        int      `json:"ledger"`
	ContractID    string   `json:"contractId"`
	Topic         []string `json:"topic"`
	TransactionID string   `json:"transactionId"`
}

// GetEvents fetches recent system/contract events matching a topic
// prefix. Used to cross-check the ingest path, never as a primary
// source (retention is bounded).
func (c *Client) GetEvents(ctx context.Context, startLedger, endLedger uint32, topicPrefix []string) ([]Event, error) {
	var res struct {
		Events []Event `json:"events"`
	}
	filters := []interface{}{
		map[string]interface{}{"topics": topicPrefix, "type": "system"},
	}
	err := c.call(ctx, "getEvents", map[string]interface{}{
		"startLedger": startLedger,
		"endLedger":   endLedger,
		"filters":     filters,
		"limit":       10000,
	}, &res)
	return res.Events, err
}

// LedgerXDRField names the getLedgers response field carrying the
// close metadata, so a future rename is a one-line change.
const LedgerXDRField = "metadataXdr"
