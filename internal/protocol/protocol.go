package protocol

import (
	"context"
	"fmt"
	"log"
	"time"
)

type Store interface {
	Get(key string) (string, error)
	Set(key string, value string, ttl time.Duration) (string, error)
	Delete(key string) (string, error)
	Len() int
	Keys() []string
	Rename(oldKey string, newKey string) (string, error)
	Clear()
	Incr(key string) (int, error)
	Decr(key string) (int, error)
	Exists(key string) bool
}

type Operation string

const (
	Get    Operation = "GET"
	Set    Operation = "SET"
	Delete Operation = "DELETE"
	Rename Operation = "RENAME"
	Clear  Operation = "CLEAR"
	Len    Operation = "LEN"
	Keys   Operation = "KEYS"
	Incr   Operation = "INCR"
	Decr   Operation = "DECR"
	Exists Operation = "EXISTS"
)

type Command struct {
	Op    Operation     `json:"op"`
	Key   string        `json:"key"`
	Value string        `json:"value"`
	TTL   time.Duration `json:"ttl"`
}

type Protocol struct {
	store Store
}

// NewProtocol создаёт диспетчер команд над store.
func NewProtocol(store Store) *Protocol {
	return &Protocol{store: store}
}

// Dispatch выполняет cmd на store, если ctx ещё не отменён.
// Неизвестная операция возвращает ошибку.
func (p *Protocol) Dispatch(ctx context.Context, cmd Command) (any, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	switch cmd.Op {
	case Get:
		log.Printf("GET key %s", cmd.Key)
		value, err := p.store.Get(cmd.Key)
		if err != nil {
			return "", err
		}
		return value, nil
	case Set:
		log.Printf("SET key %s", cmd.Key)
		value, err := p.store.Set(cmd.Key, cmd.Value, cmd.TTL)
		if err != nil {
			return "", err
		}
		return value, nil
	case Delete:
		log.Printf("DELETE key %s", cmd.Key)
		value, err := p.store.Delete(cmd.Key)
		if err != nil {
			return "", err
		}
		return value, nil
	case Rename:
		log.Printf("RENAME key %s", cmd.Key)
		value, err := p.store.Rename(cmd.Key, cmd.Value)
		if err != nil {
			return "", err
		}
		return value, nil
	case Clear:
		log.Println("CLEAR")
		p.store.Clear()
		return "", nil
	case Len:
		log.Println("LEN")
		value := p.store.Len()
		return value, nil
	case Keys:
		log.Println("KEYS")
		value := p.store.Keys()
		return value, nil
	case Incr:
		log.Printf("INCR key %s", cmd.Key)
		value, err := p.store.Incr(cmd.Key)
		if err != nil {
			return "", err
		}
		return value, nil
	case Decr:
		log.Printf("DECR key %s", cmd.Key)
		value, err := p.store.Decr(cmd.Key)
		if err != nil {
			return "", err
		}
		return value, nil
	case Exists:
		log.Printf("EXISTS key %s", cmd.Key)
		value := p.store.Exists(cmd.Key)
		return value, nil
	default:
		return nil, fmt.Errorf("invalid operation: %s", cmd.Op)
	}
}

// RestoreOnBoot последовательно проигрывает cmds через Dispatch при старте.
// Ошибки отдельных команд только логируются.
func (p *Protocol) RestoreOnBoot(cmds []Command) {
	for _, cmd := range cmds {
		value, err := p.Dispatch(context.Background(), cmd)
		if err != nil {
			log.Printf("error: %s", err)
		}

		log.Printf("value: %v", value)
	}
}
