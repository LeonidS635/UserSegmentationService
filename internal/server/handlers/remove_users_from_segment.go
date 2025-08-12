package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
	"github.com/LeonidS635/UserSegmentationService/internal/storage"
)

type (
	removeUsersFromSegmentRequest = struct {
		UserIDs []dto.UserID `json:"user_ids,omitempty"`
	}
	removeUsersFromSegmentResponse = struct{}
)

func (h Handler) RemoveUsersFromSegment(w http.ResponseWriter, r *http.Request) {
	segmentName := r.PathValue("segment_name")
	if segmentName == "" {
		http.Error(w, "segment name is required", http.StatusBadRequest)
		return
	}

	var req removeUsersFromSegmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var err error
	if len(req.UserIDs) == 0 {
		err = h.us.RemoveAllUsersFromSegment(r.Context(), segmentName)
	} else {
		err = h.us.RemoveUsersFromSegment(r.Context(), segmentName, req.UserIDs)
	}

	if err != nil {
		status := http.StatusInternalServerError
		switch {
		case errors.Is(err, storage.ErrSegmentNotFound):
			status = http.StatusNotFound
		case errors.Is(err, storage.ErrUserNotFound):
			status = http.StatusNotFound
		}

		http.Error(w, err.Error(), status)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
