package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetHealth(t *testing.T) {
	req := httptest.NewRequest("GET", "/healthz", nil)

	// record what the handler writes
	rec := httptest.NewRecorder()

	getHealth(rec, req)

	wantStatus := http.StatusOK
	if rec.Code != wantStatus {
		t.Errorf("status = %d, want = %d", rec.Code, wantStatus)
	}

	wantBody := "ok"
	if rec.Body.String() != wantBody {
		t.Errorf("body = %q, want %q", rec.Body.String(), wantBody)
	}
}
