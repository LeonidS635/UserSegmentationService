package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
	"github.com/LeonidS635/UserSegmentationService/internal/storage"
)

type (
	updateSegmentRequest = struct {
		Description string `json:"description"`
	}
	updateSegmentResponse = struct{}
)

func (h Handler) UpdateSegment(w http.ResponseWriter, r *http.Request) {
	segmentName := r.PathValue("segment_name")
	if segmentName == "" {
		http.Error(w, "segment name is required", http.StatusBadRequest)
		return
	}

	var req updateSegmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.us.UpdateSegment(
		r.Context(), dto.Segment{Name: segmentName, Description: req.Description},
	); err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, storage.ErrSegmentNotFound) {
			status = http.StatusNotFound
		}

		http.Error(w, err.Error(), status)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
