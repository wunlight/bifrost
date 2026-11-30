package auth

import (
	"errors"
	"net/http"

	"github.com/wunlight/bifrost/internal/lib/response"
	"github.com/wunlight/bifrost/internal/lib/validation"
	"github.com/wunlight/bifrost/internal/user"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var payload RegisterPayload
	if err := response.DecodeJSON(r, &payload); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := validation.Validate(payload); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	u, err := h.svc.Register(r.Context(), payload)
	if err != nil {
		if errors.Is(err, user.ErrEmailTaken) {
			response.Error(w, http.StatusConflict, user.ErrEmailTaken.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "internal server error")
		return
	}

	response.Success(w, http.StatusCreated, u)
}
