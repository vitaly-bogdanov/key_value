package values_repository

import (
	"context"
	"time"

	"github.com/vitaly-bogdanov/key_value/internal/protocol"
)

// CreateValue выполняет команду через протокол; мутации дополнительно пишутся в журнал.
// Ошибка Dispatch не дописывает журнал; ttl задаётся в секундах.
func (r *ValuesRepository) CreateValue(
	ctx context.Context,
	op protocol.Operation,
	key string,
	value string,
	ttl int,
) (any, error) {
	cmd := protocol.Command{
		Op:    op,
		Key:   key,
		Value: value,
		TTL:   time.Duration(ttl) * time.Second,
	}

	stored, err := r.protocol.Dispatch(ctx, cmd)
	if err != nil {
		return nil, err
	}

	switch op {
	case protocol.Set, protocol.Delete, protocol.Rename, protocol.Clear, protocol.Incr, protocol.Decr:
		if err := r.journal.Append(string(op), key, value, cmd.TTL); err != nil {
			return nil, err
		}
	}

	return stored, nil
}
