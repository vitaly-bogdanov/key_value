package values_service

import (
	"context"

	"github.com/vitaly-bogdanov/key_value/internal/protocol"
)

// CreateValue делегирует операцию со значением в репозиторий.
func (s *valuesService) CreateValue(
	ctx context.Context,
	op protocol.Operation,
	key string,
	value string,
	ttl int,
) (any, error) {
	return s.valuesRepository.CreateValue(ctx, op, key, value, ttl)
}
