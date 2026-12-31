package main

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"guitarpro-vcs/core/internal/archive"
	"guitarpro-vcs/core/internal/ast"
	"guitarpro-vcs/core/internal/diff"
	"guitarpro-vcs/core/internal/parser"
)

const (
	maxInspectBytes = 64 << 20
	maxDiffJSONSize = 128 << 20
)

func main() {
	addr := os.Getenv("GPVCS_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handleHealthz)
	mux.HandleFunc("POST /v1/inspect", handleInspect)
	mux.HandleFunc("POST /v1/diff", handleDiff)

	srv := &http.Server{
		Addr:              addr,
		Handler:           loggingMiddleware(mux),
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("gpvcs api listening on %s", addr)
	log.Fatal(srv.ListenAndServe())
}

func handleHealthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func handleInspect(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	body, tooLarge, err := readBounded(r.Body, maxInspectBytes)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if tooLarge {
		writeError(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("payload exceeds %d bytes", maxInspectBytes))
		return
	}
	var req inspectRequest
	if err := json.Unmarshal(body, &req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("invalid json body: %v", err))
		return
	}
	if req.Base64 == "" {
		writeError(w, http.StatusBadRequest, "base64 is required")
		return
	}

	bytes, err := base64.StdEncoding.DecodeString(req.Base64)
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("invalid base64: %v", err))
		return
	}

	extracted, score, err := parseRawGP(bytes)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"blobSha256": extracted.BlobSHA256,
		"xmlBytes":   len(extracted.GPIFXML),
		"score":      score,
	})
}

func handleDiff(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	body, tooLarge, err := readBounded(r.Body, maxDiffJSONSize)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if tooLarge {
		writeError(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("request body exceeds %d bytes", maxDiffJSONSize))
		return
	}

	var req diffRequest
	if err := json.Unmarshal(body, &req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("invalid json body: %v", err))
		return
	}
	if req.OldBase64 == "" || req.NewBase64 == "" {
		writeError(w, http.StatusBadRequest, "oldBase64 and newBase64 are required")
		return
	}

	oldBytes, err := base64.StdEncoding.DecodeString(req.OldBase64)
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("invalid oldBase64: %v", err))
		return
	}
	newBytes, err := base64.StdEncoding.DecodeString(req.NewBase64)
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("invalid newBase64: %v", err))
		return
	}

	_, oldScore, err := parseRawGP(oldBytes)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, fmt.Sprintf("old score error: %v", err))
		return
	}
	_, newScore, err := parseRawGP(newBytes)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, fmt.Sprintf("new score error: %v", err))
		return
	}

	writeJSON(w, http.StatusOK, diff.DiffScores(oldScore, newScore))
}

func readBounded(rc io.Reader, limit int64) ([]byte, bool, error) {
	data, err := io.ReadAll(io.LimitReader(rc, limit+1))
	if err != nil {
		return nil, false, err
	}
	if int64(len(data)) > limit {
		return nil, true, nil
	}
	return data, false, nil
}

func parseRawGP(raw []byte) (*archive.ExtractedScore, *ast.Score, error) {
	if len(raw) == 0 {
		return nil, nil, errors.New("empty .gp payload")
	}
	extracted, err := archive.ExtractGPIF(raw)
	if err != nil {
		return nil, nil, err
	}
	score, err := parser.ParseGPIF(extracted.GPIFXML)
	if err != nil {
		return nil, nil, err
	}
	return extracted, score, nil
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s (%s)", r.Method, r.URL.Path, time.Since(start).Round(time.Millisecond))
	})
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"error": msg})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
