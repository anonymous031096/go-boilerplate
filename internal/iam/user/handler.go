package user

import (
	"net/http"

	"go-boilerplate/internal/shared/httpx"
	"go-boilerplate/internal/shared/middleware"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// List godoc
// @Summary Danh sách users
// @Tags users
// @Produce json
// @Security BearerAuth
// @Success 200 {object} httpx.Envelope "data là mảng Response"
// @Failure 401 {object} httpx.Envelope
// @Failure 403 {object} httpx.Envelope
// @Failure 500 {object} httpx.Envelope
// @Router /users [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	users, err := h.svc.List(r.Context(), 100)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	httpx.WriteSuccess(w, http.StatusOK, users, "")
}

// GetByID godoc
// @Summary Lấy user theo id
// @Tags users
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID"
// @Success 200 {object} httpx.Envelope "data chứa Response"
// @Failure 400 {object} httpx.Envelope
// @Failure 404 {object} httpx.Envelope
// @Router /users/{id} [get]
func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		httpx.WriteError(w, http.StatusBadRequest, "missing id")
		return
	}
	u, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if err.Error() == "not found" {
			httpx.WriteError(w, http.StatusNotFound, "not found")
			return
		}
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.WriteSuccess(w, http.StatusOK, u, "")
}

// SetPermissions godoc
// @Summary Gán permission trực tiếp cho user (thay thế toàn bộ direct permissions)
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID"
// @Param body body SetPermissionsRequest true "Danh sách permission codes"
// @Success 200 {object} httpx.Envelope "data null khi thành công"
// @Failure 400 {object} httpx.Envelope
// @Failure 404 {object} httpx.Envelope
// @Router /users/{id}/permissions [put]
func (h *Handler) SetPermissions(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req SetPermissionsRequest
	if fieldErrs, err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	} else if len(fieldErrs) > 0 {
		httpx.WriteFieldErrors(w, fieldErrs)
		return
	}
	if err := h.svc.SetDirectPermissions(r.Context(), id, req.PermissionCodes); err != nil {
		status := http.StatusBadRequest
		if err.Error() == "not found" {
			status = http.StatusNotFound
		}
		httpx.WriteError(w, status, err.Error())
		return
	}
	httpx.WriteSuccess(w, http.StatusOK, nil, "")
}

// Me godoc
// @Summary Profile user hiện tại
// @Tags users
// @Produce json
// @Security BearerAuth
// @Success 200 {object} httpx.Envelope "data chứa Response"
// @Failure 401 {object} httpx.Envelope
// @Failure 404 {object} httpx.Envelope
// @Router /users/me [get]
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	uid, ok := middleware.UserID(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	u, err := h.svc.GetByID(r.Context(), uid.String())
	if err != nil {
		if err.Error() == "not found" {
			httpx.WriteError(w, http.StatusNotFound, "not found")
			return
		}
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	httpx.WriteSuccess(w, http.StatusOK, u, "")
}
