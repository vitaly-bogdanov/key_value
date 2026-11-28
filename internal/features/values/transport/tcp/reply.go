package values_tcp

import (
	"context"
	"errors"
	"time"

	"github.com/vitaly-bogdanov/key_value/internal/protocol"
	"github.com/vitaly-bogdanov/key_value/internal/pubsub"
)

var errNoSubscriber = errors.New("subscriptions are unavailable")

func (s *Session) Reply(ctx context.Context, line string) string {
	cmd, err := protocol.Parse(line)
	if err != nil {
		return protocol.FormatErr(err)
	}

	switch cmd.Op {
	case protocol.Subscribe:
		return s.changeSub(ctx, cmd.Key, true)
	case protocol.Unsubscribe:
		return s.changeSub(ctx, cmd.Key, false)
	}

	value, err := s.valuesService.CreateValue(ctx, cmd.Op, cmd.Key, cmd.Value, int(cmd.TTL/time.Second))
	if err != nil {
		return protocol.FormatErr(err)
	}
	return protocol.FormatOK(value)
}

func (s *Session) changeSub(ctx context.Context, key string, subscribe bool) string {
	slot := pubsub.SlotFrom(ctx)
	if slot == nil || s.hub == nil {
		return protocol.FormatErr(errNoSubscriber)
	}
	if subscribe {
		slot.Subscribe(s.hub, key)
	} else {
		slot.Unsubscribe(key)
	}
	return "OK"
}
