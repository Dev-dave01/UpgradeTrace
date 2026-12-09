package webhook

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Delivery posts a notification payload to a URL with retries and
// exponential backoff. It is safe to call from the notifier.
type Delivery struct {
	URL     string
	Secret  string
	Client  *http.Client
	Retries int
	// Backoff is the base delay; attempt n waits Backoff * 2^n.
	Backoff time.Duration
}

func NewDelivery(url, secret string, retries int) Delivery {
	return Delivery{
		URL:     url,
		Secret:  secret,
		Client:  &http.Client{Timeout: 10 * time.Second},
		Retries: retries,
		Backoff: 1 * time.Second,
	}
}

// Send delivers the payload. A 2xx response is success; 410 Gone
// and invalid URLs are permanent failures (no retry).
func (d Delivery) Send(ctx context.Context, payload interface{}) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	attempts := d.Retries
	if attempts < 1 {
		attempts = 1
	}
	var lastErr error
	for i := 0; i < attempts; i++ {
		if i > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(d.Backoff * time.Duration(1<<(i-1))):
			}
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.URL, bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", "upgradetrace-webhook/0.1")
		if d.Secret != "" {
			req.Header.Set("X-UpgradeTrace-Signature", Sign(d.Secret, body))
		}
		resp, err := d.Client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		resp.Body.Close()
		if resp.StatusCode/100 == 2 {
			return nil
		}
		if resp.StatusCode == http.StatusGone || resp.StatusCode == http.StatusNotFound {
			return fmt.Errorf("webhook %s permanently gone (HTTP %d)", d.URL, resp.StatusCode)
		}
		lastErr = fmt.Errorf("webhook %s returned HTTP %d", d.URL, resp.StatusCode)
	}
	return lastErr
}

// IsPermanentFailure reports whether an HTTP status should stop
// retries: 410 (gone) and 404 (never existed) mean the endpoint is
// dead.
func IsPermanentFailure(status int) bool {
	return status == http.StatusGone || status == http.StatusNotFound
}
