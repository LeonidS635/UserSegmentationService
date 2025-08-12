package handlers

import (
	"errors"
	"net/http"

	"github.com/LeonidS635/UserSegmentationService/internal/storage"
)

type (
	deleteSegmentRequest  = struct{}
	deleteSegmentResponse = struct{}
)

func (h Handler) DeleteSegment(w http.ResponseWriter, r *http.Request) {
	segmentName := r.PathValue("segment_name")
	if segmentName == "" {
		http.Error(w, "segment name is required", http.StatusBadRequest)
		return
	}

	if err := h.us.DeleteSegment(r.Context(), segmentName); err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, storage.ErrSegmentNotFound) {
			status = http.StatusNotFound
		}

		http.Error(w, err.Error(), status)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
