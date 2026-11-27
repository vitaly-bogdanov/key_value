package values_repository

import (
	"context"
	"time"

	"github.com/vitaly-bogdanov/key_value/internal/protocol"
)

// CreateValue выполняет команду через протокол; мутации сначала пишутся в журнал (WAL),
// затем применяются к store. Ошибка Append не меняет store; ошибка Dispatch оставляет
// запись в журнале (at-least-once при RestoreOnBoot). ttl задаётся в секундах.
func (r *ValuesRepository) CreateValue(
	ctx context.Context,
	op protocol.Operation,
	key string,
	value string,
	ttl int,
) (any, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	cmd := protocol.Command{
		Op:    op,
		Key:   key,
		Value: value,
		TTL:   time.Duration(ttl) * time.Second,
	}

	switch op {
	case protocol.Set, protocol.Delete, protocol.Rename, protocol.Clear, protocol.Incr, protocol.Decr:
		if err := r.journal.Append(string(op), key, value, cmd.TTL); err != nil {
			return nil, err
		}
	}

	return r.protocol.Dispatch(ctx, cmd)
}
