package webhook

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/upgrade-trace/upgradetrace/internal/model"
)

func TestSignVerify(t *testing.T) {
	body := []byte(`{"type":"upgrade"}`)
	sig := Sign("secret", body)
	if !Verify("secret", body, sig) {
		t.Fatal("signature should verify")
	}
	if Verify("wrong", body, sig) {
		t.Fatal("wrong secret must not verify")
	}
	if Verify("secret", []byte("other"), sig) {
		t.Fatal("modified body must not verify")
	}
}

func TestDeliverySuccess(t *testing.T) {
	var gotSig, gotBody string
	var count int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&count, 1)
		gotSig = r.Header.Get("X-UpgradeTrace-Signature")
		buf := make([]byte, r.ContentLength)
		_, _ = r.Body.Read(buf)
		gotBody = string(buf)
		w.WriteHeader(200)
	}))
	defer srv.Close()

	payload := model.Notification{Type: "upgrade", Ledger: 42}
	d := NewDelivery(srv.URL, "secret", 1)
	if err := d.Send(context.Background(), payload); err != nil {
		t.Fatal(err)
	}
	if atomic.LoadInt32(&count) != 1 {
		t.Fatalf("calls: %d", count)
	}
	var parsed model.Notification
	if err := json.Unmarshal([]byte(gotBody), &parsed); err != nil || parsed.Type != "upgrade" {
		t.Fatalf("body: %s %v", gotBody, err)
	}
	if !Verify("secret", []byte(gotBody), gotSig) {
		t.Fatal("delivered signature should verify")
	}
}

func TestDeliveryRetries(t *testing.T) {
	var count int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&count, 1) < 3 {
			w.WriteHeader(500)
			return
		}
		w.WriteHeader(200)
	}))
	defer srv.Close()

	d := NewDelivery(srv.URL, "", 5)
	d.Backoff = time.Millisecond
	if err := d.Send(context.Background(), map[string]string{"a": "b"}); err != nil {
		t.Fatal(err)
	}
	if atomic.LoadInt32(&count) != 3 {
		t.Fatalf("attempts: %d", count)
	}
}

func TestDeliveryPermanentGone(t *testing.T) {
	var count int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&count, 1)
		w.WriteHeader(410)
	}))
	defer srv.Close()

	d := NewDelivery(srv.URL, "", 5)
	d.Backoff = time.Millisecond
	if err := d.Send(context.Background(), map[string]string{}); err == nil {
		t.Fatal("expected error")
	}
	if atomic.LoadInt32(&count) != 1 {
		t.Fatalf("should not retry after 410, attempts: %d", count)
	}
}
