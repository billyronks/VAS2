package main

import (
	"fmt"
	"net/http"
	"os"
)

func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. Log Request (Stderr for visibility)
		fmt.Fprintf(os.Stderr, "DEBUG: CORS/Global - Method: %s, Path: %s, Origin: %s\n", r.Method, r.URL.Path, r.Header.Get("Origin"))

		// 2. Set CORS Headers (Support Credentials)
		origin := r.Header.Get("Origin")
		if origin == "" {
			origin = "https://frontend.billyronks.net" // Default fallback
		}
		
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With, X-Tenant-ID")
		w.Header().Set("Access-Control-Allow-Credentials", "true")

		// 3. Handle Preflight
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
