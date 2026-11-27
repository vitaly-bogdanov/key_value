package values_transport

import (
	"errors"
	"net/http"

	"github.com/vitaly-bogdanov/key_value/internal/protocol"
	server "github.com/vitaly-bogdanov/key_value/internal/server"
	"github.com/vitaly-bogdanov/key_value/internal/storage"
)

type CreateValueRequestDTO struct {
	Op    protocol.Operation `json:"op" validate:"required,oneof=SET GET DELETE INCR DECR EXISTS RENAME KEYS"`
	Key   string             `json:"key" validate:"required"`
	Value string             `json:"value" validate:"required"`
	TTL   int                `json:"ttl" validate:"required,min=1,max=604800"`
}

type CreateValueResponseDTO struct {
	Key   string `json:"key"`
	Value any    `json:"value"`
}

// CreateValue принимает JSON-команду, валидирует её и возвращает результат операции.
func (h *ValuesHttpHandler) CreateValue(rw http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	responseHandler := server.NewHTTPResponseHandler(rw)

	var reqDTO CreateValueRequestDTO
	if err := server.DecodeAndValidate(req, &reqDTO); err != nil {
		responseHandler.ErrorResponse(http.StatusBadRequest, err.Error())
		return
	}

	value, err := h.valuesService.CreateValue(ctx, reqDTO.Op, reqDTO.Key, reqDTO.Value, reqDTO.TTL)
	if err != nil {
		responseHandler.ErrorResponse(statusForError(err), err.Error())
		return
	}

	response := CreateValueResponseDTO{
		Key:   reqDTO.Key,
		Value: value,
	}

	responseHandler.JSONResponse(response, http.StatusOK)
}

// statusForError сопоставляет ошибки домена с HTTP-кодами.
func statusForError(err error) int {
	switch {
	case errors.Is(err, storage.KeyNotFoundError):
		return http.StatusNotFound
	case errors.Is(err, storage.KeyEmptyError), errors.Is(err, storage.InvalidValueError):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}
