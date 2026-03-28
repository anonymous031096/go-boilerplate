package todo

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

// Create godoc
// @Summary Tạo todo
// @Tags todos
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body CreateRequest true "Payload"
// @Success 201 {object} httpx.Envelope "data chứa Response"
// @Failure 400 {object} httpx.Envelope
// @Failure 401 {object} httpx.Envelope
// @Router /todos [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	uid, ok := middleware.UserID(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req CreateRequest
	if fieldErrs, err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	} else if len(fieldErrs) > 0 {
		httpx.WriteFieldErrors(w, fieldErrs)
		return
	}
	out, err := h.svc.Create(r.Context(), uid, req)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.WriteSuccess(w, http.StatusCreated, out, "")
}

// List godoc
// @Summary Danh sách todo của user hiện tại
// @Tags todos
// @Produce json
// @Security BearerAuth
// @Success 200 {object} httpx.Envelope "data là mảng Response"
// @Failure 401 {object} httpx.Envelope
// @Failure 500 {object} httpx.Envelope
// @Router /todos [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	uid, ok := middleware.UserID(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	list, err := h.svc.List(r.Context(), uid)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal")
		return
	}
	httpx.WriteSuccess(w, http.StatusOK, list, "")
}

// GetByID godoc
// @Summary Lấy todo theo id
// @Tags todos
// @Produce json
// @Security BearerAuth
// @Param id path string true "Todo ID"
// @Success 200 {object} httpx.Envelope "data chứa Response"
// @Failure 401 {object} httpx.Envelope
// @Failure 403 {object} httpx.Envelope
// @Failure 404 {object} httpx.Envelope
// @Router /todos/{id} [get]
func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	uid, ok := middleware.UserID(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	id := r.PathValue("id")
	out, err := h.svc.GetByID(r.Context(), uid, id)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "not found" {
			status = http.StatusNotFound
		}
		if err.Error() == "forbidden" {
			status = http.StatusForbidden
		}
		httpx.WriteError(w, status, err.Error())
		return
	}
	httpx.WriteSuccess(w, http.StatusOK, out, "")
}

// Update godoc
// @Summary Cập nhật todo
// @Tags todos
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Todo ID"
// @Param body body UpdateRequest true "Payload"
// @Success 200 {object} httpx.Envelope "data chứa Response"
// @Failure 400 {object} httpx.Envelope
// @Failure 401 {object} httpx.Envelope
// @Failure 403 {object} httpx.Envelope
// @Failure 404 {object} httpx.Envelope
// @Router /todos/{id} [put]
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	uid, ok := middleware.UserID(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	id := r.PathValue("id")
	var req UpdateRequest
	if fieldErrs, err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	} else if len(fieldErrs) > 0 {
		httpx.WriteFieldErrors(w, fieldErrs)
		return
	}
	out, err := h.svc.Update(r.Context(), uid, id, req)
	if err != nil {
		status := http.StatusBadRequest
		if err.Error() == "not found" {
			status = http.StatusNotFound
		}
		if err.Error() == "forbidden" {
			status = http.StatusForbidden
		}
		httpx.WriteError(w, status, err.Error())
		return
	}
	httpx.WriteSuccess(w, http.StatusOK, out, "")
}

// Delete godoc
// @Summary Xóa todo
// @Tags todos
// @Security BearerAuth
// @Param id path string true "Todo ID"
// @Success 200 {object} httpx.Envelope "data null khi xóa thành công"
// @Failure 401 {object} httpx.Envelope
// @Failure 404 {object} httpx.Envelope
// @Router /todos/{id} [delete]
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	uid, ok := middleware.UserID(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	id := r.PathValue("id")
	if err := h.svc.Delete(r.Context(), uid, id); err != nil {
		status := http.StatusBadRequest
		if err.Error() == "not found" {
			status = http.StatusNotFound
		}
		httpx.WriteError(w, status, err.Error())
		return
	}
	httpx.WriteSuccess(w, http.StatusOK, nil, "")
}
