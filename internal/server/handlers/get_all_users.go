package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
)

type (
	getAllUsersRequest  = struct{}
	getAllUsersResponse = struct {
		Users []dto.User `json:"users"`
		Page  int        `json:"page"`
		Limit int        `json:"limit"`
		Total int        `json:"total"`
	}
)

func (h Handler) GetAllUsers(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	var users []dto.User
	var err error

	var page, limit int
	if q.Get("all") == "true" {
		users, err = h.us.GetAllUsers(r.Context())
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

		users, err = h.us.GetAllUsersPaginated(r.Context(), page, limit)
	}

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(
		getAllUsersResponse{
			Users: users,
			Page:  page,
			Limit: limit,
			Total: len(users),
		},
	); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

	return
}
