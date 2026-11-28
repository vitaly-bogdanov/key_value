package tests

import (
	"testing"
	"time"
)

func TestSubscribeReceivesChanges(t *testing.T) {
	application := newApp(t, 1000, "")
	sub := application.dial(t)

	if raw := sub.request(t, "SUBSCRIBE user"); raw != "OK" {
		t.Fatalf("subscribe %s", raw)
	}
	if raw := application.command(t, "SET user 1 60"); raw != "OK 1" {
		t.Fatalf("SET %s", raw)
	}
	if raw := sub.read(t); raw != "MSG user SET 1" {
		t.Fatalf("set msg %s", raw)
	}
	if raw := application.command(t, "INCR user"); raw != "OK 2" {
		t.Fatalf("INCR %s", raw)
	}
	if raw := sub.read(t); raw != "MSG user INCR 2" {
		t.Fatalf("incr msg %s", raw)
	}
	if raw := application.command(t, "DELETE user"); raw != "OK 2" {
		t.Fatalf("DELETE %s", raw)
	}
	if raw := sub.read(t); raw != "MSG user DELETE 2" {
		t.Fatalf("delete msg %s", raw)
	}
}

func TestOwnReplyPrecedesMessage(t *testing.T) {
	application := newApp(t, 1000, "")
	sub := application.dial(t)

	if raw := sub.request(t, "SUBSCRIBE user"); raw != "OK" {
		t.Fatalf("subscribe %s", raw)
	}
	if raw := sub.request(t, "SET user 1 60"); raw != "OK 1" {
		t.Fatalf("SET %s", raw)
	}
	if raw := sub.read(t); raw != "MSG user SET 1" {
		t.Fatalf("msg %s", raw)
	}
}

func TestRenameNotifiesOldAndNewKey(t *testing.T) {
	application := newApp(t, 1000, "")
	sub := application.dial(t)

	if raw := sub.request(t, "SUBSCRIBE user"); raw != "OK" {
		t.Fatalf("subscribe user %s", raw)
	}
	if raw := sub.request(t, "SUBSCRIBE account"); raw != "OK" {
		t.Fatalf("subscribe account %s", raw)
	}
	if raw := application.command(t, "SET user 1 60"); raw != "OK 1" {
		t.Fatalf("SET %s", raw)
	}
	if raw := sub.read(t); raw != "MSG user SET 1" {
		t.Fatalf("set msg %s", raw)
	}
	if raw := application.command(t, "RENAME user account"); raw != "OK 1" {
		t.Fatalf("RENAME %s", raw)
	}
	if raw := sub.read(t); raw != "MSG user RENAME account" {
		t.Fatalf("rename msg %s", raw)
	}
	if raw := sub.read(t); raw != "MSG account SET 1" {
		t.Fatalf("new key msg %s", raw)
	}
}

func TestUnsubscribeStopsMessages(t *testing.T) {
	application := newApp(t, 1000, "")
	sub := application.dial(t)

	if raw := sub.request(t, "SUBSCRIBE user"); raw != "OK" {
		t.Fatalf("subscribe %s", raw)
	}
	if raw := sub.request(t, "UNSUBSCRIBE user"); raw != "OK" {
		t.Fatalf("unsubscribe %s", raw)
	}
	if raw := application.command(t, "SET user 1 60"); raw != "OK 1" {
		t.Fatalf("SET %s", raw)
	}

	_ = sub.conn.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
	if _, err := sub.r.ReadString('\n'); err == nil {
		t.Fatal("unexpected message after unsubscribe")
	}
}

func TestEvictionNotifiesSubscriber(t *testing.T) {
	application := newApp(t, 1, "")
	sub := application.dial(t)

	if raw := sub.request(t, "SUBSCRIBE a"); raw != "OK" {
		t.Fatalf("subscribe %s", raw)
	}
	if raw := application.command(t, "SET a 1 60"); raw != "OK 1" {
		t.Fatalf("SET a %s", raw)
	}
	if raw := sub.read(t); raw != "MSG a SET 1" {
		t.Fatalf("set msg %s", raw)
	}
	if raw := application.command(t, "SET b 2 60"); raw != "OK 2" {
		t.Fatalf("SET b %s", raw)
	}
	if raw := sub.read(t); raw != "MSG a EXPIRE 1" {
		t.Fatalf("expire msg %s", raw)
	}
}

func TestClosedSubscriberReceivesNothing(t *testing.T) {
	application := newApp(t, 1000, "")
	sub := application.dial(t)
	if raw := sub.request(t, "SUBSCRIBE user"); raw != "OK" {
		t.Fatalf("subscribe %s", raw)
	}
	_ = sub.conn.Close()

	if raw := application.command(t, "SET user 1 60"); raw != "OK 1" {
		t.Fatalf("SET %s", raw)
	}
}
