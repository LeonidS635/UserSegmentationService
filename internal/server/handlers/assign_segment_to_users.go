package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
	"github.com/LeonidS635/UserSegmentationService/internal/storage"
)

type (
	assignSegmentToUsersRequest = struct {
		UserIDs []dto.UserID `json:"user_ids"`
	}
	assignSegmentToRandomUsersRequest = struct {
		Percentage float32 `json:"percentage"`
	}
	assignSegmentToUsersResponse = struct {
		AssignedN int `json:"assigned_users_count"`
	}
)

func (h Handler) AssignSegmentToUsers(w http.ResponseWriter, r *http.Request) {
	segmentName := r.PathValue("segment_name")
	if segmentName == "" {
		http.Error(w, "segment name is required", http.StatusBadRequest)
		return
	}

	var req assignSegmentToUsersRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	assignedN, err := h.us.AssignSegmentToUsers(r.Context(), segmentName, req.UserIDs)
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

	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(assignSegmentToUsersResponse{assignedN}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h Handler) AssignSegmentToRandomUsers(w http.ResponseWriter, r *http.Request) {
	segmentName := r.PathValue("segment_name")
	if segmentName == "" {
		http.Error(w, "segment name is required", http.StatusBadRequest)
		return
	}

	var req assignSegmentToRandomUsersRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	assignedN, err := h.us.AssignSegmentToRandomUsers(r.Context(), segmentName, req.Percentage)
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

	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(assignSegmentToUsersResponse{assignedN}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
