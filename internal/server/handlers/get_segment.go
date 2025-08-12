package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/LeonidS635/UserSegmentationService/internal/storage"
)

type (
	getSegmentRequest  = struct{}
	getSegmentResponse = struct{}
)

func (h Handler) GetSegment(w http.ResponseWriter, r *http.Request) {
	segmentName := r.PathValue("segment_name")
	if segmentName == "" {
		http.Error(w, "segment name is required", http.StatusBadRequest)
		return
	}

	segment, err := h.us.GetSegment(r.Context(), segmentName)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, storage.ErrSegmentNotFound) {
			status = http.StatusNotFound
		}

		http.Error(w, err.Error(), status)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(segment); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
