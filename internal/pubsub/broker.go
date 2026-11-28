package pubsub

import "sync"

// Sender доставляет одну строку в соединение. Реализация не должна блокировать отправителя.
type Sender func(line string)

// Broker хранит подписки соединений на ключи.
type Broker struct {
	mu    sync.Mutex
	next  uint64
	byKey map[string]map[uint64]*Subscriber
	bySub map[uint64]map[string]struct{}
}

// Subscriber — одно TCP-соединение и набор ключей, на которые оно подписано.
type Subscriber struct {
	id   uint64
	send Sender
	b    *Broker
}

// New создаёт пустой список подписок.
func New() *Broker {
	return &Broker{
		byKey: map[string]map[uint64]*Subscriber{},
		bySub: map[uint64]map[string]struct{}{},
	}
}

// Add регистрирует отправителя и возвращает подписчика без ключей.
func (b *Broker) Add(send Sender) *Subscriber {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.next++
	sub := &Subscriber{id: b.next, send: send, b: b}
	b.bySub[sub.id] = map[string]struct{}{}
	return sub
}

// Subscribe подписывает соединение на key. Повторный вызов ничего не меняет.
func (s *Subscriber) Subscribe(key string) {
	s.b.mu.Lock()
	defer s.b.mu.Unlock()

	keys, ok := s.b.bySub[s.id]
	if !ok {
		return
	}
	if _, exists := keys[key]; exists {
		return
	}
	keys[key] = struct{}{}
	if s.b.byKey[key] == nil {
		s.b.byKey[key] = map[uint64]*Subscriber{}
	}
	s.b.byKey[key][s.id] = s
}

// Unsubscribe снимает подписку на key.
func (s *Subscriber) Unsubscribe(key string) {
	s.b.mu.Lock()
	defer s.b.mu.Unlock()
	s.b.remove(s.id, key)
}

// Close снимает все подписки соединения.
func (s *Subscriber) Close() {
	s.b.mu.Lock()
	defer s.b.mu.Unlock()

	keys := s.b.bySub[s.id]
	for key := range keys {
		s.b.remove(s.id, key)
	}
	delete(s.b.bySub, s.id)
}

func (b *Broker) remove(id uint64, key string) {
	keys := b.bySub[id]
	delete(keys, key)
	subs := b.byKey[key]
	delete(subs, id)
	if len(subs) == 0 {
		delete(b.byKey, key)
	}
}

// Publish рассылает MSG подписчикам key. Отправка идёт без удержания блокировки брокера.
func (b *Broker) Publish(key, op, value string) {
	b.mu.Lock()
	subs := b.byKey[key]
	list := make([]*Subscriber, 0, len(subs))
	for _, sub := range subs {
		list = append(list, sub)
	}
	b.mu.Unlock()

	line := format(key, op, value)
	for _, sub := range list {
		if sub.send != nil {
			sub.send(line)
		}
	}
}

func format(key, op, value string) string {
	if value == "" {
		return "MSG " + key + " " + op
	}
	return "MSG " + key + " " + op + " " + value
}
