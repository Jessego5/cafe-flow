// This serves GET /wait, the length of the line and what it costs to join it,
// for callers that want those numbers without the whole menu. It asks the
// FastAPI app for them rather than reading the database, because the wait is
// computed in core/ and a second implementation here would be free to disagree.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

const upstreamTimeout = 3 * time.Second

// Wait is the part of the app's /menu response this endpoint passes on.
// The pointers are null when the cafe is unstaffed: there is no wait to quote,
// and a zero would read as "come now". QueueDepth is a pointer only so that a
// response without it can be told apart from an empty line.
type Wait struct {
	QueueDepth      *int     `json:"queue_depth"`
	WaitEstimateS   *float64 `json:"wait_estimate_s"`
	SecondsPerOrder *float64 `json:"seconds_per_order"`
	Provenance      string   `json:"provenance"`
}

func fetchWait(ctx context.Context, client *http.Client, upstream string) (Wait, error) {
	var wait Wait
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, upstream+"/menu", nil)
	if err != nil {
		return wait, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return wait, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return wait, fmt.Errorf("/menu returned %s", resp.Status)
	}
	if err := json.NewDecoder(resp.Body).Decode(&wait); err != nil {
		return wait, fmt.Errorf("decoding /menu: %w", err)
	}
	if wait.QueueDepth == nil {
		return wait, errors.New("/menu has no queue_depth")
	}
	return wait, nil
}

func newHandler(client *http.Client, upstream string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /wait", func(w http.ResponseWriter, r *http.Request) {
		wait, err := fetchWait(r.Context(), client, upstream)
		if err != nil {
			log.Printf("GET /wait: %v", err)
			writeJSON(w, http.StatusBadGateway, map[string]string{"detail": "cafe-flow is unavailable"})
			return
		}
		writeJSON(w, http.StatusOK, wait)
	})
	return mux
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("writing response: %v", err)
	}
}

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func main() {
	addr := env("WAIT_ADDR", "localhost:8080")
	upstream := strings.TrimRight(env("CAFE_API_URL", "http://localhost:8000"), "/")

	server := &http.Server{
		Addr:              addr,
		Handler:           newHandler(&http.Client{Timeout: upstreamTimeout}, upstream),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("serving /wait on %s from %s", addr, upstream)
	log.Fatal(server.ListenAndServe())
}
