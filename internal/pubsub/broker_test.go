package pubsub

import (
	"sync"
	"testing"
)

func TestPublishReachesSubscribers(t *testing.T) {
	t.Parallel()

	b := New()
	var mu sync.Mutex
	var got []string
	sub := b.Add(func(line string) {
		mu.Lock()
		got = append(got, line)
		mu.Unlock()
	})
	sub.Subscribe("user")
	sub.Subscribe("user")

	b.Publish("user", "SET", "1")
	b.Publish("other", "SET", "2")

	mu.Lock()
	defer mu.Unlock()
	if len(got) != 1 || got[0] != "MSG user SET 1" {
		t.Fatalf("messages %v", got)
	}
}

func TestUnsubscribeAndClose(t *testing.T) {
	t.Parallel()

	b := New()
	var mu sync.Mutex
	var got []string
	send := func(line string) {
		mu.Lock()
		got = append(got, line)
		mu.Unlock()
	}
	first := b.Add(send)
	second := b.Add(send)
	first.Subscribe("user")
	second.Subscribe("user")

	first.Unsubscribe("user")
	b.Publish("user", "SET", "1")
	second.Close()
	b.Publish("user", "SET", "2")

	mu.Lock()
	defer mu.Unlock()
	if len(got) != 1 || got[0] != "MSG user SET 1" {
		t.Fatalf("messages %v", got)
	}
}

func TestPublishEmptyValue(t *testing.T) {
	t.Parallel()

	b := New()
	var got string
	sub := b.Add(func(line string) { got = line })
	sub.Subscribe("user")
	b.Publish("user", "EXPIRE", "")
	if got != "MSG user EXPIRE" {
		t.Fatalf("message %s", got)
	}
}
