package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
	"github.com/LeonidS635/UserSegmentationService/internal/storage"
)

type (
	removeUserFromSegmentsRequest = struct {
		Segments []dto.SegmentName `json:"segments"`
	}
	removeUserFromSegmentsResponse = struct{}
)

func (h Handler) RemoveUserFromSegments(w http.ResponseWriter, r *http.Request) {
	userIDStr := r.PathValue("user_id")
	if userIDStr == "" {
		http.Error(w, "user id required", http.StatusBadRequest)
		return
	}

	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		http.Error(w, "user id must be valid integer", http.StatusBadRequest)
		return
	}

	var req removeUserFromSegmentsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if len(req.Segments) == 0 {
		if err := h.us.RemoveUserFromAllSegments(r.Context(), userID); err != nil {
			status := http.StatusInternalServerError
			if errors.Is(err, storage.ErrUserNotFound) {
				status = http.StatusNotFound
			}

			http.Error(w, err.Error(), status)
			return
		}
	} else {
		if err := h.us.RemoveUserFromSegments(r.Context(), userID, req.Segments); err != nil {
			status := http.StatusInternalServerError
			if errors.Is(err, storage.ErrUserNotFound) {
				status = http.StatusNotFound
			}

			http.Error(w, err.Error(), status)
			return
		}
	}

	w.WriteHeader(http.StatusNoContent)
}
