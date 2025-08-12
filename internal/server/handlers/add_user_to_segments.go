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
	addUserToSegmentsRequest = struct {
		Segments []dto.SegmentName `json:"segments"`
	}
	addUserToSegmentsResponse = struct{}
)

func (h Handler) AddUserToSegments(w http.ResponseWriter, r *http.Request) {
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

	var req addUserToSegmentsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.us.AddUserToSegments(r.Context(), userID, req.Segments); err != nil {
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
