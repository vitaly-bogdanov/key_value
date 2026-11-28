package pubsub

import "context"

type slotKey struct{}

// Slot связывает TCP-соединение с его подписчиком.
type Slot struct {
	send Sender
	sub  *Subscriber
}

// NewSlot создаёт слот соединения. send вызывается для каждой строки MSG.
func NewSlot(send Sender) *Slot {
	return &Slot{send: send}
}

// WithSlot кладёт слот соединения в ctx.
func WithSlot(ctx context.Context, slot *Slot) context.Context {
	return context.WithValue(ctx, slotKey{}, slot)
}

// SlotFrom достаёт слот соединения. Для фоновой рассылки его нет.
func SlotFrom(ctx context.Context) *Slot {
	slot, _ := ctx.Value(slotKey{}).(*Slot)
	return slot
}

// Subscribe подписывает это соединение на key.
func (s *Slot) Subscribe(b *Broker, key string) {
	if s.sub == nil {
		s.sub = b.Add(s.send)
	}
	s.sub.Subscribe(key)
}

// Unsubscribe снимает подписку этого соединения с key.
func (s *Slot) Unsubscribe(key string) {
	if s.sub == nil {
		return
	}
	s.sub.Unsubscribe(key)
}

// Close снимает соединение со всех ключей.
func (s *Slot) Close() {
	if s.sub == nil {
		return
	}
	s.sub.Close()
	s.sub = nil
}
