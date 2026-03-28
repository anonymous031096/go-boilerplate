package httpx

import (
	"encoding/json"
	"net/http"
)

// Envelope là cấu trúc JSON thống nhất cho mọi HTTP status (2xx–5xx).
type Envelope struct {
	Success bool   `json:"success"`
	Data    any    `json:"data"`
	Message string `json:"message"`
}

// WriteJSON ghi JSON thô (trường hợp đặc biệt; ưu tiên WriteSuccess / WriteError).
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// WriteSuccess ghi { "success": true, "data": data, "message": message }.
func WriteSuccess(w http.ResponseWriter, status int, data any, message string) {
	WriteJSON(w, status, Envelope{Success: true, Data: data, Message: message})
}

// WriteError ghi { "success": false, "data": null, "message": message } (4xx/5xx).
func WriteError(w http.ResponseWriter, status int, message string) {
	WriteJSON(w, status, Envelope{Success: false, Data: nil, Message: message})
}

// WriteFieldErrors ghi 400 với data là map lỗi theo field (tên json).
func WriteFieldErrors(w http.ResponseWriter, fieldErrors map[string]string) {
	WriteJSON(w, http.StatusBadRequest, Envelope{Success: false, Data: fieldErrors, Message: "validation failed"})
}

// DecodeJSON đọc body JSON vào v.
func DecodeJSON(r *http.Request, v any) error {
	return json.NewDecoder(r.Body).Decode(v)
}
