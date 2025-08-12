package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
)

type (
	getAllSegmentsRequest  = struct{}
	getAllSegmentsResponse = struct {
		Segments []dto.Segment `json:"segments"`
		Page     int           `json:"page"`
		Limit    int           `json:"limit"`
		Total    int           `json:"total"`
	}
)

func (h Handler) GetAllSegments(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	var segments []dto.Segment
	var err error

	var page, limit int
	if q.Get("all") == "true" {
		segments, err = h.us.GetAllSegments(r.Context())
	} else {
		var convErr error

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

		segments, err = h.us.GetAllSegmentsPaginated(r.Context(), page, limit)
	}

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(
		getAllSegmentsResponse{
			Segments: segments,
			Page:     page,
			Limit:    limit,
			Total:    len(segments),
		},
	); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

	return
}
