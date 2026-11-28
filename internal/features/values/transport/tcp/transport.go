package values_tcp

import (
	"context"

	"github.com/vitaly-bogdanov/key_value/internal/protocol"
	"github.com/vitaly-bogdanov/key_value/internal/pubsub"
)

type ValuesService interface {
	CreateValue(ctx context.Context, op protocol.Operation, key string, value string, ttl int) (any, error)
}

type Session struct {
	valuesService ValuesService
	hub           *pubsub.Broker
}

// NewSession создаёт обработчик строк текстового протокола поверх сервиса значений.
func NewSession(valuesService ValuesService, hub *pubsub.Broker) *Session {
	return &Session{valuesService: valuesService, hub: hub}
}
