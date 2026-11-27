package server

import (
	"encoding/json"
	"net/http"
)

type HTTPResponseHandler struct {
	rw http.ResponseWriter
}

// NewHTTPResponseHandler создаёт помощник записи ответов в rw.
func NewHTTPResponseHandler(rw http.ResponseWriter) *HTTPResponseHandler {
	return &HTTPResponseHandler{rw: rw}
}

// JSONResponse пишет statusCode и responseBody как JSON.
func (h *HTTPResponseHandler) JSONResponse(
	responseBody any,
	statusCode int,
) {
	h.rw.Header().Set("Content-Type", "application/json")
	h.rw.WriteHeader(statusCode)
	if err := json.NewEncoder(h.rw).Encode(responseBody); err != nil {
		// Заголовки уже отправлены — дописываем текст ошибки в тело.
		_, _ = h.rw.Write([]byte(err.Error()))
	}
}

// ErrorResponse пишет statusCode и текст ошибки в тело ответа.
func (h *HTTPResponseHandler) ErrorResponse(
	statusCode int,
	errorMessage string,
) {
	h.rw.Header().Set("Content-Type", "application/json")
	h.rw.WriteHeader(statusCode)
	_, _ = h.rw.Write([]byte(errorMessage))
}
