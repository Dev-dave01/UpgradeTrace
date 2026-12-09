// Package rpc is a minimal Stellar JSON-RPC client covering the
// methods UpgradeTrace needs: getLedgers (live tail),
// getLatestLedger, getLedgerEntries (reconciliation), and getEvents
// (cross-check).
package rpc

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const id = "upgradetrace"

// Client talks to one Stellar RPC endpoint.
type Client struct {
	URL  string
	HTTP *http.Client
	// MaxAttempts for transient failures; 1 means no retries.
	MaxAttempts int
}

func New(url string) *Client {
	return &Client{
		URL:         url,
		HTTP:        &http.Client{Timeout: 60 * time.Second},
		MaxAttempts: 3,
	}
}

func (c *Client) endpoint() *Client { return c }

type request struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      string      `json:"id"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params"`
}

func (c *Client) call(ctx context.Context, method string, params interface{}, result interface{}) error {
	if params == nil {
		params = struct{}{}
	}
	body, err := json.Marshal(request{JSONRPC: "2.0", ID: id, Method: method, Params: params})
	if err != nil {
		return err
	}
	attempts := c.MaxAttempts
	if attempts < 1 {
		attempts = 1
	}
	var lastErr error
	for i := 0; i < attempts; i++ {
		if i > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(i) * 2 * time.Second):
			}
		}
		lastErr = c.attempt(ctx, body, result)
		if lastErr == nil {
			return nil
		}
	}
	return lastErr
}

func (c *Client) attempt(ctx context.Context, body []byte, result interface{}) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var env struct {
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&env); err != nil {
		return fmt.Errorf("rpc %s: decode response: %w", c.URL, err)
	}
	if env.Error != nil {
		return fmt.Errorf("rpc error %d: %s", env.Error.Code, env.Error.Message)
	}
	if err := json.Unmarshal(env.Result, result); err != nil {
		return fmt.Errorf("rpc %s: decode result: %w", c.URL, err)
	}
	return nil
}

// NewWithRetries builds a client with a custom retry budget (the
// backfill uses fewer, longer attempts).
func NewWithRetries(url string, maxAttempts int) *Client {
	c := New(url)
	if maxAttempts >= 1 {
		c.MaxAttempts = maxAttempts
	}
	return c
}
