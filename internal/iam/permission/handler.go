package permission

import (
	"net/http"

	"go-boilerplate/internal/shared/httpx"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// List godoc
// @Summary Danh sách permissions
// @Tags permissions
// @Produce json
// @Security BearerAuth
// @Success 200 {object} httpx.Envelope "data là mảng Item"
// @Failure 500 {object} httpx.Envelope
// @Router /permissions [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.List(r.Context())
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal")
		return
	}
	httpx.WriteSuccess(w, http.StatusOK, list, "")
}
