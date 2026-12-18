package user

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"user-api/internal/constant/dto/response"
	apperrors "user-api/internal/constant/errors"
	userservice "user-api/internal/service/user"
)

type Handler struct {
	userService *userservice.UserService
}

func NewHandler(userService *userservice.UserService) *Handler {
	return &Handler{
		userService: userService,
	}
}

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	users, err := h.userService.GetAll(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to retrieve users")
		return
	}

	userResponses := make([]response.UserResponse, 0, len(users))

	for _, u := range users {
		userResponses = append(userResponses, response.UserResponse{
			ID:    u.ID,
			Name:  u.Name,
			Email: u.Email,
			Role:  u.Role,
		})
	}

	writeJSON(w, http.StatusOK, userResponses)
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid user ID")
		return
	}

	u, err := h.userService.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, apperrors.ErrUserNotFound) {
			writeError(w, http.StatusNotFound, "user not found")
			return
		}

		writeError(w, http.StatusInternalServerError, "failed to retrieve user")
		return
	}

	userResponse := response.UserResponse{
		ID:    u.ID,
		Name:  u.Name,
		Email: u.Email,
		Role:  u.Role,
	}

	writeJSON(w, http.StatusOK, userResponse)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid user ID")
		return
	}

	err = h.userService.Delete(r.Context(), id)
	if err != nil {
		if errors.Is(err, apperrors.ErrUserNotFound) {
			writeError(w, http.StatusNotFound, "user not found")
			return
		}

		writeError(w, http.StatusInternalServerError, "failed to delete user")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		return
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{
		"error": message,
	})
}
