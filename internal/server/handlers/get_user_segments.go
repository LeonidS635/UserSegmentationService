package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
	"github.com/LeonidS635/UserSegmentationService/internal/storage"
)

type (
	getUserSegmentsRequest  = struct{}
	getUserSegmentsResponse = struct {
		Segments []dto.SegmentName `json:"segments"`
		Page     int               `json:"page"`
		Limit    int               `json:"limit"`
		Total    int               `json:"total"`
	}
)

func (h Handler) GetUserSegments(w http.ResponseWriter, r *http.Request) {
	userIDStr := r.PathValue("user_id")
	if userIDStr == "" {
		http.Error(w, "user id required", http.StatusBadRequest)
		return
	}

	userID, convErr := strconv.ParseInt(userIDStr, 10, 64)
	if convErr != nil {
		http.Error(w, "user id must be valid integer", http.StatusBadRequest)
		return
	}

	q := r.URL.Query()

	var segments []dto.SegmentName
	var err error

	var page, limit int
	if q.Get("all") == "true" {
		segments, err = h.us.GetUserSegments(r.Context(), userID)
	} else {
		pageStr, segmentsPerPageStr := q.Get("page"), q.Get("limit")
		page, convErr = strconv.Atoi(pageStr)
		if pageStr == "" || convErr != nil {
			http.Error(w, fmt.Sprintf("page parametr must be valid integer"), http.StatusBadRequest)
			return
		}
		limit, convErr = strconv.Atoi(segmentsPerPageStr)
		if segmentsPerPageStr == "" || convErr != nil {
			http.Error(w, fmt.Sprintf("limit parametr must be valid integer"), http.StatusBadRequest)
			return
		}

		segments, err = h.us.GetUserSegmentsPaginated(r.Context(), userID, page, limit)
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

	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(
		getUserSegmentsResponse{
			Segments: segments,
			Page:     page,
			Limit:    limit,
			Total:    len(segments),
		},
	); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
