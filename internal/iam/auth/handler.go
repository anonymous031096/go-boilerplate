package auth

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

// Signup godoc
// @Summary Đăng ký user (gán role USER)
// @Tags auth
// @Accept json
// @Produce json
// @Param body body SignupRequest true "Payload"
// @Success 201 {object} httpx.Envelope "data chứa TokenPair"
// @Failure 400 {object} httpx.Envelope
// @Failure 401 {object} httpx.Envelope
// @Router /auth/signup [post]
func (h *Handler) Signup(w http.ResponseWriter, r *http.Request) {
	var req SignupRequest
	if fieldErrs, err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	} else if len(fieldErrs) > 0 {
		httpx.WriteFieldErrors(w, fieldErrs)
		return
	}

	tokens, err := h.svc.Signup(r.Context(), req)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	httpx.WriteSuccess(w, http.StatusCreated, tokens, "")
}

// Signin godoc
// @Summary Đăng nhập
// @Tags auth
// @Accept json
// @Produce json
// @Param body body SigninRequest true "Payload"
// @Success 200 {object} httpx.Envelope "data chứa TokenPair"
// @Failure 400 {object} httpx.Envelope
// @Failure 401 {object} httpx.Envelope
// @Router /auth/signin [post]
func (h *Handler) Signin(w http.ResponseWriter, r *http.Request) {
	var req SigninRequest
	if fieldErrs, err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	} else if len(fieldErrs) > 0 {
		httpx.WriteFieldErrors(w, fieldErrs)
		return
	}

	tokens, err := h.svc.Signin(r.Context(), req)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	httpx.WriteSuccess(w, http.StatusOK, tokens, "")
}

// Refresh godoc
// @Summary Làm mới access token (refresh JWT)
// @Tags auth
// @Accept json
// @Produce json
// @Param body body RefreshRequest true "Payload"
// @Success 200 {object} httpx.Envelope "data chứa TokenPair"
// @Failure 400 {object} httpx.Envelope
// @Router /auth/refresh [post]
func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req RefreshRequest
	if fieldErrs, err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	} else if len(fieldErrs) > 0 {
		httpx.WriteFieldErrors(w, fieldErrs)
		return
	}

	tokens, err := h.svc.Refresh(r.Context(), req.RefreshToken)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	httpx.WriteSuccess(w, http.StatusOK, tokens, "")
}

func writeAuthError(w http.ResponseWriter, err error) {
	msg := err.Error()
	status := http.StatusBadRequest
	if msg == "invalid credentials" {
		status = http.StatusUnauthorized
	}
	httpx.WriteError(w, status, msg)
}
