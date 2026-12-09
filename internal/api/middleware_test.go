package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/upgrade-trace/upgradetrace/internal/observ"
)

func TestRecoverMiddleware(t *testing.T) {
	var h http.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	})
	wrapped := recoverMiddleware(h)
	rec := httptest.NewRecorder()
	wrapped.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 500 {
		t.Fatalf("code: %d", rec.Code)
	}
}

func TestMetricsMiddleware(t *testing.T) {
	before := observ.Global.HTTPRequests.Load()
	var h http.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	})
	wrapped := metricsMiddleware(h)
	wrapped.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	if observ.Global.HTTPRequests.Load() != before+1 {
		t.Fatal("request not counted")
	}
	// A 500 counts as a server error.
	beforeErrs := observ.Global.HTTPServerErrs.Load()
	h = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
	})
	metricsMiddleware(h).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	if observ.Global.HTTPServerErrs.Load() != beforeErrs+1 {
		t.Fatal("5xx not counted")
	}
}
