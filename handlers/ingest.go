package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"poc-k8s-jobs/store"
)

type IngestHandler struct {
	store *store.Store
}

func NewIngestHandler(s *store.Store) *IngestHandler {
	return &IngestHandler{store: s}
}

type ingestPayload struct {
	Works []ingestWork `json:"works"`
}

type ingestWork struct {
	Title           string        `json:"title"`
	DurationSeconds int           `json:"duration_seconds"`
	IceWorkKey      string        `json:"ice_work_key"`
	IPs             []ingestIP    `json:"ips"`
	Usages          []ingestUsage `json:"usages"`
}

type ingestIP struct {
	Name string `json:"name"`
	Role string `json:"role"`
}

type ingestUsage struct {
	SourceName string    `json:"source_name"`
	StartedAt  time.Time `json:"started_at"`
	EndedAt    time.Time `json:"ended_at"`
}

func (h *IngestHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var payload ingestPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}

	for _, work := range payload.Works {
		workID, err := h.store.UpsertWork(work.Title, work.DurationSeconds, work.IceWorkKey)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "upsert work: "+err.Error())
			return
		}

		for _, ip := range work.IPs {
			ipID, err := h.store.UpsertIP(ip.Name, ip.Role)
			if err != nil {
				writeError(w, http.StatusInternalServerError, "upsert ip: "+err.Error())
				return
			}
			if err := h.store.LinkWorkIP(workID, ipID); err != nil {
				writeError(w, http.StatusInternalServerError, "link work_ip: "+err.Error())
				return
			}
		}

		for _, u := range work.Usages {
			src, err := h.store.GetSourceByName(u.SourceName)
			if err != nil {
				writeError(w, http.StatusBadRequest, "source not found: "+u.SourceName)
				return
			}
			if err := h.store.UpsertUsage(workID, src.ID, u.StartedAt, u.EndedAt); err != nil {
				writeError(w, http.StatusInternalServerError, "upsert usage: "+err.Error())
				return
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
