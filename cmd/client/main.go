package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"time"

	"github.com/vitaly-bogdanov/key_value/internal/protocol"
)

const usageText = `Использование:
  client [-addr host:port] <команда> [аргументы]

Команды:
  set [-ttl секунды] <ключ> <значение>
  get <ключ>
  delete <ключ>
  exists <ключ>
  incr <ключ>
  decr <ключ>
  rename <ключ> <новый ключ>
  keys
  subscribe <ключ>
  unsubscribe <ключ>

-addr по умолчанию 127.0.0.1:6379
-ttl по умолчанию 60, задаётся только у set
subscribe читает сообщения, пока сервер не закроет соединение
`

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

// run разбирает флаги и команду, шлёт одну строку на TCP-сервер и печатает ответ.
func run(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("client", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	addr := fs.String("addr", "127.0.0.1:6379", "адрес сервера")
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
	if cmd.Op == protocol.Subscribe {
		return listen(*addr, protocol.Format(cmd), out)
	}

	payload, err := exchange(*addr, protocol.Format(cmd))
	if err != nil {
		return err
	}
	return printValue(out, cmd.Op, payload)
}

// parse превращает имя команды и аргументы в команду текстового протокола.
func parse(name string, args []string) (protocol.Command, error) {
	switch strings.ToLower(name) {
	case "set":
		return parseSet(args)
	case "rename":
		if len(args) != 2 {
			return protocol.Command{}, usageError{msg: "rename: нужны <ключ> и <новый ключ>\n" + usageText}
		}
		return protocol.Command{Op: protocol.Rename, Key: args[0], Value: args[1]}, nil
	case "keys":
		if len(args) != 0 {
			return protocol.Command{}, usageError{msg: "keys: аргументы не нужны\n" + usageText}
		}
		return protocol.Command{Op: protocol.Keys}, nil
	case "get", "delete", "exists", "incr", "decr", "subscribe", "unsubscribe":
		if len(args) != 1 {
			return protocol.Command{}, usageError{msg: name + ": нужен <ключ>\n" + usageText}
		}
		return protocol.Command{Op: protocol.Operation(strings.ToUpper(name)), Key: args[0]}, nil
	default:
		return protocol.Command{}, usageError{msg: "неизвестная команда: " + name + "\n" + usageText}
	}
}

// parseSet разбирает set [-ttl N] <ключ> <значение>.
func parseSet(args []string) (protocol.Command, error) {
	fs := flag.NewFlagSet("set", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	ttl := fs.Int("ttl", 60, "время жизни в секундах")
	if err := fs.Parse(args); err != nil {
		return protocol.Command{}, usageError{msg: usageText}
	}
	if fs.NArg() != 2 {
		return protocol.Command{}, usageError{msg: "set: нужны <ключ> и <значение>\n" + usageText}
	}
	return protocol.Command{
		Op:    protocol.Set,
		Key:   fs.Arg(0),
		Value: fs.Arg(1),
		TTL:   time.Duration(*ttl) * time.Second,
	}, nil
}

// exchange открывает TCP-соединение, пишет одну команду и читает одну строку ответа.
func exchange(addr, line string) (string, error) {
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return "", err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))

	if _, err := fmt.Fprintf(conn, "%s\n", line); err != nil {
		return "", err
	}

	reply, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		return "", err
	}
	reply = strings.TrimRight(reply, "\r\n")
	if strings.HasPrefix(reply, "ERR ") {
		return "", errors.New(strings.TrimPrefix(reply, "ERR "))
	}
	if reply == "OK" {
		return "", nil
	}
	if !strings.HasPrefix(reply, "OK ") {
		return "", fmt.Errorf("неожиданный ответ: %s", reply)
	}
	return strings.TrimPrefix(reply, "OK "), nil
}

// listen пишет команду и печатает каждую следующую строку, пока соединение не закроется.
func listen(addr, line string, out io.Writer) error {
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()

	if _, err := fmt.Fprintf(conn, "%s\n", line); err != nil {
		return err
	}
	reader := bufio.NewReader(conn)
	for {
		reply, err := reader.ReadString('\n')
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
		if _, err := fmt.Fprintln(out, strings.TrimRight(reply, "\r\n")); err != nil {
			return err
		}
	}
}

// printValue печатает payload ответа. Список ключей выводится по одному на строку.
func printValue(out io.Writer, op protocol.Operation, payload string) error {
	if payload == "" {
		_, err := fmt.Fprintln(out)
		return err
	}
	if op == protocol.Keys {
		for _, key := range strings.Fields(payload) {
			if _, err := fmt.Fprintln(out, key); err != nil {
				return err
			}
		}
		return nil
	}
	_, err := fmt.Fprintln(out, payload)
	return err
}
