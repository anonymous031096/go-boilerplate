package role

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

// Create godoc
// @Summary Tạo role
// @Tags roles
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body Request true "Payload"
// @Success 201 {object} httpx.Envelope "data chứa Response"
// @Failure 400 {object} httpx.Envelope
// @Failure 403 {object} httpx.Envelope
// @Router /roles [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req Request
	if fieldErrs, err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	} else if len(fieldErrs) > 0 {
		httpx.WriteFieldErrors(w, fieldErrs)
		return
	}
	out, err := h.svc.Create(r.Context(), req)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteSuccess(w, http.StatusCreated, out, "")
}

// Update godoc
// @Summary Cập nhật role
// @Tags roles
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Role ID"
// @Param body body Request true "Payload"
// @Success 200 {object} httpx.Envelope "data chứa Response"
// @Failure 400 {object} httpx.Envelope
// @Failure 403 {object} httpx.Envelope
// @Failure 404 {object} httpx.Envelope
// @Router /roles/{id} [put]
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req Request
	if fieldErrs, err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	} else if len(fieldErrs) > 0 {
		httpx.WriteFieldErrors(w, fieldErrs)
		return
	}
	out, err := h.svc.Update(r.Context(), id, req)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteSuccess(w, http.StatusOK, out, "")
}

// List godoc
// @Summary Danh sách roles
// @Tags roles
// @Produce json
// @Security BearerAuth
// @Success 200 {object} httpx.Envelope "data là mảng Response"
// @Failure 500 {object} httpx.Envelope
// @Router /roles [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.List(r.Context())
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal")
		return
	}
	httpx.WriteSuccess(w, http.StatusOK, list, "")
}

// GetByID godoc
// @Summary Lấy role theo id
// @Tags roles
// @Produce json
// @Security BearerAuth
// @Param id path string true "Role ID"
// @Success 200 {object} httpx.Envelope "data chứa Response"
// @Failure 400 {object} httpx.Envelope
// @Failure 404 {object} httpx.Envelope
// @Router /roles/{id} [get]
func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	out, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteSuccess(w, http.StatusOK, out, "")
}

// Delete godoc
// @Summary Xóa role
// @Tags roles
// @Security BearerAuth
// @Param id path string true "Role ID"
// @Success 200 {object} httpx.Envelope "data null khi xóa thành công"
// @Failure 400 {object} httpx.Envelope
// @Failure 403 {object} httpx.Envelope
// @Failure 404 {object} httpx.Envelope
// @Router /roles/{id} [delete]
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := h.svc.Delete(r.Context(), id); err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteSuccess(w, http.StatusOK, nil, "")
}

func writeErr(w http.ResponseWriter, err error) {
	msg := err.Error()
	status := http.StatusBadRequest
	switch msg {
	case "not found":
		status = http.StatusNotFound
	case "cannot delete system role", "cannot modify system role":
		status = http.StatusForbidden
	}
	httpx.WriteError(w, status, msg)
}
