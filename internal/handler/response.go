package handler

import "net/http"

// APIResponse 统一响应格式
type APIResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func SuccessResponse(data interface{}) APIResponse {
	return APIResponse{Code: 0, Message: "success", Data: data}
}

func ErrorResponse(code int, msg string) APIResponse {
	return APIResponse{Code: code, Message: msg, Data: nil}
}

// Common error responses to keep handler code concise.
var (
	ErrBadRequest  = func(msg string) (int, APIResponse) { return http.StatusBadRequest, ErrorResponse(400, msg) }
	ErrInternal    = func(msg string) (int, APIResponse) { return http.StatusInternalServerError, ErrorResponse(500, msg) }
	ErrNotFound    = func(msg string) (int, APIResponse) { return http.StatusNotFound, ErrorResponse(404, msg) }
)
