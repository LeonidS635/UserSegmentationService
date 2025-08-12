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
	getSegmentUsersRequest  = struct{}
	getSegmentUsersResponse = struct {
		UserIDs []dto.UserID `json:"user_ids"`
		Page    int          `json:"page"`
		Limit   int          `json:"limit"`
		Total   int          `json:"total"`
	}
)

func (h Handler) GetSegmentUsers(w http.ResponseWriter, r *http.Request) {
	segmentName := r.PathValue("segment_name")
	if segmentName == "" {
		http.Error(w, "segment name is required", http.StatusBadRequest)
		return
	}

	q := r.URL.Query()

	var users []dto.UserID
	var err error

	var page, limit int
	if q.Get("all") == "true" {
		users, err = h.us.GetSegmentUsers(r.Context(), segmentName)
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

		users, err = h.us.GetSegmentUsersPaginated(r.Context(), segmentName, page, limit)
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
		getSegmentUsersResponse{
			UserIDs: users,
			Page:    page,
			Limit:   limit,
			Total:   len(users),
		},
	); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
