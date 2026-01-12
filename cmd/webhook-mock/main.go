package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"sync/atomic"
	"time"
)

var (
	requestCount int64
	failureCount int64
	successCount int64
)

func main() {
	port := flag.String("port", "9090", "server port")
	failRate := flag.Float64("fail-rate", 0.0, "failure rate (0.0 - 1.0)")
	delay := flag.Duration("delay", 0, "response delay")
	flag.Parse()

	http.HandleFunc("/webhook", func(w http.ResponseWriter, r *http.Request) {
		handleWebhook(w, r, *failRate, *delay)
	})

	http.HandleFunc("/stats", handleStats)

	http.HandleFunc("/reset", func(w http.ResponseWriter, r *http.Request) {
		atomic.StoreInt64(&requestCount, 0)
		atomic.StoreInt64(&failureCount, 0)
		atomic.StoreInt64(&successCount, 0)
		w.Write([]byte(`{"status": "reset"}`))
	})

	addr := fmt.Sprintf(":%s", *port)
	log.Printf("webhook mock server starting on %s (fail-rate: %.2f, delay: %s)", addr, *failRate, *delay)

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

func handleWebhook(w http.ResponseWriter, r *http.Request, failRate float64, delay time.Duration) {
	atomic.AddInt64(&requestCount, 1)

	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "failed to read body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	webhookID := r.Header.Get("X-Webhook-ID")
	userID := r.Header.Get("X-User-ID")

	var payload map[string]interface{}
	if err := json.Unmarshal(body, &payload); err != nil {
		log.Printf("[%s] webhook_id=%s user_id=%s - invalid JSON: %s",
			time.Now().Format(time.RFC3339), webhookID, userID, string(body))
	} else {
		formatted, _ := json.MarshalIndent(payload, "", "  ")
		log.Printf("[%s] webhook_id=%s user_id=%s\n%s",
			time.Now().Format(time.RFC3339), webhookID, userID, string(formatted))
	}

	if delay > 0 {
		time.Sleep(delay)
	}

	if failRate > 0 && rand.Float64() < failRate {
		atomic.AddInt64(&failureCount, 1)
		log.Printf("[%s] webhook_id=%s - simulated failure",
			time.Now().Format(time.RFC3339), webhookID)
		http.Error(w, `{"error": "simulated failure"}`, http.StatusInternalServerError)
		return
	}

	atomic.AddInt64(&successCount, 1)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status": "received"}`))
}

func handleStats(w http.ResponseWriter, r *http.Request) {
	stats := map[string]int64{
		"total_requests": atomic.LoadInt64(&requestCount),
		"success":        atomic.LoadInt64(&successCount),
		"failures":       atomic.LoadInt64(&failureCount),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}
