package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWait(t *testing.T) {
	cases := []struct {
		name           string
		upstreamStatus int
		upstreamBody   string
		wantStatus     int
		wantBody       string
	}{
		{
			"open", 200,
			`{"items":[],"queue_depth":6,"wait_estimate_s":194.9,"seconds_per_order":32.5,"provenance":"p"}`,
			200, `{"queue_depth":6,"wait_estimate_s":194.9,"seconds_per_order":32.5,"provenance":"p"}`,
		},
		{
			"unstaffed stays null", 200,
			`{"queue_depth":0,"wait_estimate_s":null,"seconds_per_order":null,"provenance":"p"}`,
			200, `{"queue_depth":0,"wait_estimate_s":null,"seconds_per_order":null,"provenance":"p"}`,
		},
		{"upstream error", 500, `{}`, 502, `{"detail":"cafe-flow is unavailable"}`},
		{"not json", 200, `<html>`, 502, `{"detail":"cafe-flow is unavailable"}`},
		{"not the cafe", 200, `{}`, 502, `{"detail":"cafe-flow is unavailable"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/menu" {
					t.Errorf("asked for %s, want /menu", r.URL.Path)
				}
				w.WriteHeader(tc.upstreamStatus)
				w.Write([]byte(tc.upstreamBody))
			}))
			defer upstream.Close()

			rec := httptest.NewRecorder()
			newHandler(upstream.Client(), upstream.URL).ServeHTTP(rec, httptest.NewRequest("GET", "/wait", nil))

			if rec.Code != tc.wantStatus {
				t.Errorf("status %d, want %d", rec.Code, tc.wantStatus)
			}
			if got := strings.TrimSpace(rec.Body.String()); got != tc.wantBody {
				t.Errorf("body %s, want %s", got, tc.wantBody)
			}
		})
	}
}
