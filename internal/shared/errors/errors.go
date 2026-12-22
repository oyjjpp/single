package errors

import "net/http"

// AppError is a typed application error mapped to an HTTP response.
type AppError struct {
	Code       int
	Message    string
	HTTPStatus int
}

func (e *AppError) Error() string {
	return e.Message
}

func New(code int, message string, httpStatus int) *AppError {
	return &AppError{Code: code, Message: message, HTTPStatus: httpStatus}
}

var (
	ErrBadRequest     = New(400, "请求参数错误", http.StatusBadRequest)
	ErrUnauthorized   = New(401, "未登录或登录已过期", http.StatusUnauthorized)
	ErrForbidden      = New(403, "无权访问", http.StatusForbidden)
	ErrNotFound       = New(404, "资源不存在", http.StatusNotFound)
	ErrConflict       = New(409, "资源冲突", http.StatusConflict)
	ErrTooManyRequest = New(429, "请求过于频繁", http.StatusTooManyRequests)
	ErrInternal       = New(500, "服务器内部错误", http.StatusInternalServerError)
	ErrUnavailable    = New(503, "服务暂不可用", http.StatusServiceUnavailable)
)

func BadRequest(message string) *AppError {
	return New(400, message, http.StatusBadRequest)
}

func Unauthorized(message string) *AppError {
	if message == "" {
		return ErrUnauthorized
	}
	return New(401, message, http.StatusUnauthorized)
}

func Forbidden(message string) *AppError {
	if message == "" {
		return ErrForbidden
	}
	return New(403, message, http.StatusForbidden)
}

func NotFound(message string) *AppError {
	if message == "" {
		return ErrNotFound
	}
	return New(404, message, http.StatusNotFound)
}

func Conflict(message string) *AppError {
	if message == "" {
		return ErrConflict
	}
	return New(409, message, http.StatusConflict)
}
