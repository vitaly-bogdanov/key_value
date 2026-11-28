package protocol

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"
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
	Get         Operation = "GET"
	Set         Operation = "SET"
	Delete      Operation = "DELETE"
	Rename      Operation = "RENAME"
	Clear       Operation = "CLEAR"
	Len         Operation = "LEN"
	Keys        Operation = "KEYS"
	Incr        Operation = "INCR"
	Decr        Operation = "DECR"
	Exists      Operation = "EXISTS"
	Subscribe   Operation = "SUBSCRIBE"
	Unsubscribe Operation = "UNSUBSCRIBE"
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

// Parse разбирает строку текстового протокола в Command.
// Слова разделяются пробелами, значение и ключ — одно слово без пробелов.
// TTL в строке задаётся целым числом секунд и сохраняется как time.Duration.
//
//	SET <key> <value> <ttl>
//	GET <key>
//	DELETE <key>
//	EXISTS <key>
//	INCR <key>
//	DECR <key>
//	RENAME <key> <new>
//	KEYS
//	SUBSCRIBE <key>
//	UNSUBSCRIBE <key>
func Parse(line string) (Command, error) {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return Command{}, fmt.Errorf("empty command")
	}

	op := Operation(strings.ToUpper(fields[0]))
	switch op {
	case Set:
		if len(fields) != 4 {
			return Command{}, fmt.Errorf("SET: need <key> <value> <ttl>")
		}
		ttl, err := strconv.Atoi(fields[3])
		if err != nil || ttl < 1 {
			return Command{}, fmt.Errorf("SET: ttl must be a positive number of seconds")
		}
		return Command{Op: op, Key: fields[1], Value: fields[2], TTL: time.Duration(ttl) * time.Second}, nil
	case Get, Delete, Exists, Incr, Decr, Subscribe, Unsubscribe:
		if len(fields) != 2 {
			return Command{}, fmt.Errorf("%s: need <key>", op)
		}
		return Command{Op: op, Key: fields[1]}, nil
	case Rename:
		if len(fields) != 3 {
			return Command{}, fmt.Errorf("RENAME: need <key> <new>")
		}
		return Command{Op: op, Key: fields[1], Value: fields[2]}, nil
	case Keys:
		if len(fields) != 1 {
			return Command{}, fmt.Errorf("KEYS: no arguments")
		}
		return Command{Op: op}, nil
	default:
		return Command{}, fmt.Errorf("unknown command: %s", fields[0])
	}
}

// Format собирает строку команды без завершающего перевода строки.
func Format(cmd Command) string {
	switch cmd.Op {
	case Set:
		return fmt.Sprintf("SET %s %s %d", cmd.Key, cmd.Value, int(cmd.TTL/time.Second))
	case Get, Delete, Exists, Incr, Decr, Subscribe, Unsubscribe:
		return fmt.Sprintf("%s %s", cmd.Op, cmd.Key)
	case Rename:
		return fmt.Sprintf("RENAME %s %s", cmd.Key, cmd.Value)
	case Keys:
		return "KEYS"
	default:
		return string(cmd.Op)
	}
}

// FormatOK кодирует успешный ответ одной строкой.
func FormatOK(value any) string {
	switch value := value.(type) {
	case []string:
		if len(value) == 0 {
			return "OK"
		}
		return "OK " + strings.Join(value, " ")
	case string:
		if value == "" {
			return "OK"
		}
		return "OK " + value
	case bool:
		if value {
			return "OK true"
		}
		return "OK false"
	default:
		return fmt.Sprintf("OK %v", value)
	}
}

// FormatErr кодирует ошибку одной строкой.
func FormatErr(err error) string {
	msg := strings.ReplaceAll(err.Error(), "\n", " ")
	return "ERR " + msg
}
