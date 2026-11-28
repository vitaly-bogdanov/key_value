package values_repository

import (
	"context"
	"fmt"
	"strconv"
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

	result, err := r.protocol.Dispatch(ctx, cmd)
	if err != nil {
		return nil, err
	}
	r.publish(cmd, result)
	return result, nil
}

// publish сообщает подписчикам об уже применённой мутации.
// Восстановление журнала идёт через Dispatch напрямую и сюда не попадает.
func (r *ValuesRepository) publish(cmd protocol.Command, value any) {
	if r.hub == nil {
		return
	}
	text := pubsubText(value)
	switch cmd.Op {
	case protocol.Set:
		r.hub.Publish(cmd.Key, "SET", text)
	case protocol.Delete:
		r.hub.Publish(cmd.Key, "DELETE", text)
	case protocol.Incr:
		r.hub.Publish(cmd.Key, "INCR", text)
	case protocol.Decr:
		r.hub.Publish(cmd.Key, "DECR", text)
	case protocol.Rename:
		r.hub.Publish(cmd.Key, "RENAME", cmd.Value)
		r.hub.Publish(cmd.Value, "SET", text)
	}
}

func pubsubText(value any) string {
	switch value := value.(type) {
	case string:
		return value
	case int:
		return strconv.Itoa(value)
	default:
		return fmt.Sprint(value)
	}
}
