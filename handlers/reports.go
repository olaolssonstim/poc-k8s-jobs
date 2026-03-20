package handlers

import (
	"encoding/json"
	"net/http"

	"poc-k8s-jobs/jobs"
)

type ReportsHandler struct {
	jobs *jobs.Client
}

func NewReportsHandler(jc *jobs.Client) *ReportsHandler {
	return &ReportsHandler{jobs: jc}
}

func (h *ReportsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	jobName, err := h.jobs.CreateWorkerJob(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "create job: "+err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]string{"job": jobName})
}
