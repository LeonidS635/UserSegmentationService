package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/LeonidS635/UserSegmentationService/internal/storage"
)

type (
	removeUserRequest  = struct{}
	removeUserResponse = struct{}
)

func (h Handler) RemoveUser(w http.ResponseWriter, r *http.Request) {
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

	if err := h.us.RemoveUser(r.Context(), userID); err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, storage.ErrUserNotFound) {
			status = http.StatusNotFound
		}

		http.Error(w, err.Error(), status)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
