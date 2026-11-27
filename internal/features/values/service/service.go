package values_service

import (
	"context"

	"github.com/vitaly-bogdanov/key_value/internal/protocol"
)

type ValuesRepository interface {
	CreateValue(
		ctx context.Context,
		op protocol.Operation,
		key string,
		value string,
		ttl int,
	) (any, error)
}

type valuesService struct {
	valuesRepository ValuesRepository
}

// NewValuesService создаёт сервис значений поверх репозитория.
func NewValuesService(valuesRepository ValuesRepository) *valuesService {
	return &valuesService{valuesRepository: valuesRepository}
}
