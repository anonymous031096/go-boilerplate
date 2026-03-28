package middleware

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"go-boilerplate/internal/config"
	"go-boilerplate/internal/iam/auth"
)

// Bảng màu giống gin/logger.go (defaultLogFormatter).
const (
	ansiGreen   = "\033[97;42m"
	ansiWhite   = "\033[90;47m"
	ansiYellow  = "\033[90;43m"
	ansiRed     = "\033[97;41m"
	ansiBlue    = "\033[97;44m"
	ansiMagenta = "\033[97;45m"
	ansiCyan    = "\033[97;46m"
	ansiReset   = "\033[0m"
)

// RequestLog ghi log giống Gin defaultLogger (gin/logger.go): thời gian local, truncate latency, IP, METHOD + path (%#v).
// Thêm cột email ở cuối dòng; không có JWT hợp lệ thì "anonymous".
// Ghi ra os.Stdout (không dùng package log) để không thêm prefix timestamp trùng với [GIN].
func RequestLog(cfg *config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &responseRecorder{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(rec, r)

			latency := time.Since(start)
			latency = ginTruncateLatency(latency)

			path := r.URL.Path
			if raw := r.URL.RawQuery; raw != "" {
				path = path + "?" + raw
			}

			email := clientEmail(r, cfg)
			ip := clientIP(r)

			var statusColor, methodColor, reset string
			if logUseColor() {
				statusColor = ginStatusCodeColor(rec.status)
				methodColor = ginMethodColor(r.Method)
				reset = ansiReset
			}

			// Giống gin defaultLogFormatter: màu status + màu method; thêm | email ở cuối.
			line := fmt.Sprintf("[GIN] %v |%s %3d %s| %8v | %15s |%s %-7s %s %#v | %s\n",
				time.Now().Format("2006/01/02 - 15:04:05"),
				statusColor, rec.status, reset,
				latency,
				ip,
				methodColor, r.Method, reset,
				path,
				email,
			)
			_, _ = os.Stdout.WriteString(line)
		})
	}
}

func logUseColor() bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

func ginStatusCodeColor(code int) string {
	switch {
	case code >= http.StatusContinue && code < http.StatusOK:
		return ansiWhite
	case code >= http.StatusOK && code < http.StatusMultipleChoices:
		return ansiGreen
	case code >= http.StatusMultipleChoices && code < http.StatusBadRequest:
		return ansiWhite
	case code >= http.StatusBadRequest && code < http.StatusInternalServerError:
		return ansiYellow
	default:
		return ansiRed
	}
}

func ginMethodColor(method string) string {
	switch method {
	case http.MethodGet:
		return ansiBlue
	case http.MethodPost:
		return ansiCyan
	case http.MethodPut:
		return ansiYellow
	case http.MethodDelete:
		return ansiRed
	case http.MethodPatch:
		return ansiGreen
	case http.MethodHead:
		return ansiMagenta
	case http.MethodOptions:
		return ansiWhite
	default:
		return ansiReset
	}
}

// ginTruncateLatency giống gin/logger.go defaultLogFormatter.
func ginTruncateLatency(d time.Duration) time.Duration {
	switch {
	case d > time.Minute:
		return d.Truncate(10 * time.Second)
	case d > time.Second:
		return d.Truncate(10 * time.Millisecond)
	case d > time.Millisecond:
		return d.Truncate(10 * time.Microsecond)
	default:
		return d
	}
}

func clientEmail(r *http.Request, cfg *config.Config) string {
	raw := r.Header.Get("Authorization")
	if raw == "" || !strings.HasPrefix(strings.ToLower(raw), "bearer ") {
		return "anonymous"
	}
	token := strings.TrimSpace(raw[7:])
	claims, err := auth.ParseAccessToken(token, cfg.AccessSecret)
	if err != nil || claims.Email == "" {
		return "anonymous"
	}
	return claims.Email
}

func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return strings.TrimSpace(xri)
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

type responseRecorder struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (rec *responseRecorder) WriteHeader(code int) {
	if !rec.wrote {
		rec.status = code
		rec.wrote = true
	}
	rec.ResponseWriter.WriteHeader(code)
}

func (rec *responseRecorder) Write(b []byte) (int, error) {
	if !rec.wrote {
		rec.status = http.StatusOK
		rec.wrote = true
	}
	return rec.ResponseWriter.Write(b)
}

var _ http.Flusher = (*responseRecorder)(nil)

func (rec *responseRecorder) Flush() {
	if f, ok := rec.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}
