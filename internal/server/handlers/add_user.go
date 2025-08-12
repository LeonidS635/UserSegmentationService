package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/LeonidS635/UserSegmentationService/internal/dto"
	"github.com/LeonidS635/UserSegmentationService/internal/storage"
)

type (
	addUserRequest  = dto.User
	addUserResponse = struct{}
)

func (h Handler) AddUser(w http.ResponseWriter, r *http.Request) {
	var req addUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.us.AddUser(r.Context(), req); err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, storage.ErrUserAlreadyExists) {
			status = http.StatusConflict
		}

		http.Error(w, err.Error(), status)
		return
	}

	w.WriteHeader(http.StatusCreated)
}
