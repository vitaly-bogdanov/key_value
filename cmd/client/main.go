package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/vitaly-bogdanov/key_value/internal/protocol"
)

const usageText = `Использование:
  client [-addr URL] <команда> [аргументы]

Команды:
  set [-ttl секунды] <ключ> <значение>
  get <ключ>
  delete <ключ>
  exists <ключ>
  incr <ключ>
  decr <ключ>
  rename <ключ> <новый ключ>
  keys

-addr по умолчанию http://127.0.0.1:8080
-ttl по умолчанию 60, задаётся только у set
`

type request struct {
	Op    protocol.Operation `json:"op"`
	Key   string             `json:"key"`
	Value string             `json:"value"`
	TTL   int                `json:"ttl"`
}

type usageError struct {
	msg string
}

// Error возвращает текст ошибки использования CLI.
func (e usageError) Error() string {
	return e.msg
}

// main запускает CLI-клиент и завершает процесс с кодом 2 при ошибке usage.
func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		var usage usageError
		if errors.As(err, &usage) {
			fmt.Fprintln(os.Stderr, usage.msg)
			os.Exit(2)
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run разбирает флаги и команду, шлёт POST /values и печатает value в out.
func run(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("client", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	addr := fs.String("addr", "http://127.0.0.1:8080", "адрес сервера")
	if err := fs.Parse(args); err != nil {
		return usageError{msg: usageText}
	}
	if fs.NArg() == 0 {
		return usageError{msg: usageText}
	}

	cmd, err := parse(fs.Arg(0), fs.Args()[1:])
	if err != nil {
		return err
	}

	raw, err := post(strings.TrimRight(*addr, "/")+"/values", cmd)
	if err != nil {
		return err
	}
	return printValue(out, raw)
}

// parse превращает имя команды и аргументы в тело HTTP-запроса.
func parse(name string, args []string) (request, error) {
	switch strings.ToLower(name) {
	case "set":
		return parseSet(args)
	case "rename":
		if len(args) != 2 {
			return request{}, usageError{msg: "rename: нужны <ключ> и <новый ключ>\n" + usageText}
		}
		return request{Op: protocol.Rename, Key: args[0], Value: args[1], TTL: 60}, nil
	case "keys":
		if len(args) != 0 {
			return request{}, usageError{msg: "keys: аргументы не нужны\n" + usageText}
		}
		return request{Op: protocol.Keys, Key: "-", Value: "-", TTL: 60}, nil
	case "get", "delete", "exists", "incr", "decr":
		if len(args) != 1 {
			return request{}, usageError{msg: name + ": нужен <ключ>\n" + usageText}
		}
		return request{Op: protocol.Operation(strings.ToUpper(name)), Key: args[0], Value: "-", TTL: 60}, nil
	default:
		return request{}, usageError{msg: "неизвестная команда: " + name + "\n" + usageText}
	}
}

// parseSet разбирает set [-ttl N] <ключ> <значение>.
func parseSet(args []string) (request, error) {
	fs := flag.NewFlagSet("set", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	ttl := fs.Int("ttl", 60, "время жизни в секундах")
	if err := fs.Parse(args); err != nil {
		return request{}, usageError{msg: usageText}
	}
	if fs.NArg() != 2 {
		return request{}, usageError{msg: "set: нужны <ключ> и <значение>\n" + usageText}
	}
	return request{Op: protocol.Set, Key: fs.Arg(0), Value: fs.Arg(1), TTL: *ttl}, nil
}

// post отправляет cmd как JSON на url и возвращает тело ответа при HTTP 200.
func post(url string, cmd request) ([]byte, error) {
	body, err := json.Marshal(cmd)
	if err != nil {
		return nil, err
	}

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	payload, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", resp.Status, strings.TrimSpace(string(payload)))
	}
	return payload, nil
}

// printValue извлекает поле value из JSON-ответа и печатает его в удобочитаемом виде.
func printValue(out io.Writer, raw []byte) error {
	var body struct {
		Value json.RawMessage `json:"value"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		_, err = fmt.Fprintf(out, "%s\n", raw)
		return err
	}

	var value any
	if err := json.Unmarshal(body.Value, &value); err != nil {
		_, err = fmt.Fprintf(out, "%s\n", body.Value)
		return err
	}

	switch value := value.(type) {
	case string:
		_, err := fmt.Fprintln(out, value)
		return err
	case []any:
		for _, item := range value {
			if _, err := fmt.Fprintln(out, item); err != nil {
				return err
			}
		}
		return nil
	}

	encoded, err := json.Marshal(value)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, string(encoded))
	return err
}
