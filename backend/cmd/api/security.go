package main

import (
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// Fixed one-minute buckets for a single API replica. Only the isolated
// production network accepts the client IP set by the edge proxy.
func protect(next http.Handler) http.Handler {
	var mu sync.Mutex
	counts := map[string]int{}
	var minute int64
	trusted := os.Getenv("TRUST_EDGE") == "true"
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		path := r.URL.Path
		limit := 0
		key := ""
		switch {
		case strings.HasPrefix(path, "/api/v1/auth/") && path != "/api/v1/auth/logout":
			limit = 20
			key = path + ":"
		case strings.HasPrefix(path, "/api/v1/products/barcode/"):
			limit = 30
			key = "barcode:"
		default:
			next.ServeHTTP(w, r)
			return
		}
		ip, _, _ := net.SplitHostPort(r.RemoteAddr)
		if trusted {
			if addr := net.ParseIP(r.Header.Get("X-FoodRadar-IP")); addr != nil {
				ip = addr.String()
			}
		}
		key += ip
		mu.Lock()
		if now := time.Now().Unix() / 60; now != minute {
			minute = now
			counts = map[string]int{}
		}
		counts[key]++
		blocked := counts[key] > limit
		mu.Unlock()
		if blocked {
			w.Header().Set("Retry-After", "60")
			http.Error(w, "Слишком много запросов. Повторите через минуту.", 429)
			return
		}
		next.ServeHTTP(w, r)
	})
}
