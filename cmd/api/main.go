package main

import (
	"log"
	"net/http"
	"os"

	"poc-k8s-jobs/db"
	"poc-k8s-jobs/handlers"
	"poc-k8s-jobs/jobs"
	"poc-k8s-jobs/store"
)

func main() {
	dsn := mustEnv("DB_DSN")
	namespace := getEnv("K8S_NAMESPACE", "poc-k8s-jobs")
	workerImage := getEnv("WORKER_IMAGE", "poc-k8s-jobs:latest")

	database, err := db.Open(dsn)
	if err != nil {
		log.Fatalf("db.Open: %v", err)
	}
	defer database.Close()

	st := store.New(database)

	jobClient, err := jobs.NewClient(namespace, workerImage)
	if err != nil {
		log.Fatalf("jobs.NewClient: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.Handle("POST /ingest", handlers.NewIngestHandler(st))
	mux.Handle("POST /reports/generate", handlers.NewReportsHandler(jobClient))

	addr := getEnv("LISTEN_ADDR", ":8080")
	log.Printf("listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("ListenAndServe: %v", err)
	}
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("required env var %s is not set", key)
	}
	return v
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
