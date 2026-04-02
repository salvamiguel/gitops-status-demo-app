package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

var (
	Version   = "dev"
	startTime = time.Now()
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", handleHealth)
	mux.HandleFunc("/api/status", handleStatus)
	mux.HandleFunc("/", handleIndex)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("gitops-status-demo %s listening on :%s\n", Version, port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, "static/index.html")
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "ok",
		"version": Version,
	})
}

func handleStatus(w http.ResponseWriter, r *http.Request) {
	hostname, _ := os.Hostname()
	color := os.Getenv("APP_COLOR")
	if color == "" {
		color = defaultColor()
	}
	env := os.Getenv("ENV")
	if env == "" {
		env = "local"
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"version":  Version,
		"hostname": hostname,
		"env":      env,
		"color":    color,
		"uptime":   time.Since(startTime).Round(time.Second).String(),
	})
}

func defaultColor() string {
	switch {
	case strings.HasPrefix(Version, "v1"):
		return "#22c55e"
	case strings.HasPrefix(Version, "v2"):
		return "#3b82f6"
	case strings.HasPrefix(Version, "v3"):
		return "#a855f7"
	default:
		return "#6b7280"
	}
}
