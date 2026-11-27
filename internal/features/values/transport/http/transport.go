package values_transport

import (
	"context"
	"net/http"

	"github.com/vitaly-bogdanov/key_value/internal/protocol"
	server "github.com/vitaly-bogdanov/key_value/internal/server"
)

type ValuesService interface {
	CreateValue(ctx context.Context, op protocol.Operation, key string, value string, ttl int) (any, error)
}

type ValuesHttpHandler struct {
	valuesService ValuesService
}

// NewValuesHttpHandler создаёт HTTP-обработчик операций со значениями.
func NewValuesHttpHandler(valuesService ValuesService) *ValuesHttpHandler {
	return &ValuesHttpHandler{valuesService: valuesService}
}

// Router возвращает маршруты feature values (POST /values).
func (h *ValuesHttpHandler) Router() []server.Route {
	routes := []server.Route{
		{
			Method:  http.MethodPost,
			Path:    "/values",
			Handler: h.CreateValue,
		},
	}

	return routes
}
