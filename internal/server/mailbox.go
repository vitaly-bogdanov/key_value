package server

import "sync"

// mailbox сериализует запись в одно соединение.
// Пока обработчик команды работает, MSG откладываются и уходят после ответа.
type mailbox struct {
	mu       sync.Mutex
	out      chan string
	done     chan struct{}
	hold     bool
	closed   bool
	deferred []string
}

func newMailbox(size int) *mailbox {
	return &mailbox{
		out:  make(chan string, size),
		done: make(chan struct{}),
	}
}

func (m *mailbox) Hold() {
	m.mu.Lock()
	m.hold = true
	m.mu.Unlock()
}

// Send ставит строку в очередь. Во время Hold она ждёт Release.
// Если буфер полон, строка отбрасывается.
func (m *mailbox) Send(line string) {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return
	}
	if m.hold {
		m.deferred = append(m.deferred, line)
		m.mu.Unlock()
		return
	}
	ch := m.out
	done := m.done
	m.mu.Unlock()

	select {
	case ch <- line:
	case <-done:
	default:
	}
}

// Reply ставит ответ команды в очередь и не отбрасывает его, пока соединение живо.
func (m *mailbox) Reply(line string) {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return
	}
	ch := m.out
	done := m.done
	m.mu.Unlock()

	select {
	case ch <- line:
	case <-done:
	}
}

// Release отпускает отложенные MSG после ответа команды.
func (m *mailbox) Release() {
	m.mu.Lock()
	lines := m.deferred
	m.deferred = nil
	m.hold = false
	if m.closed {
		m.mu.Unlock()
		return
	}
	ch := m.out
	done := m.done
	m.mu.Unlock()

	for _, line := range lines {
		select {
		case ch <- line:
		case <-done:
			return
		default:
		}
	}
}

// Close будит отправителей и останавливает писателя.
func (m *mailbox) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return
	}
	m.closed = true
	close(m.done)
}

// Lines отдаёт канал писателю соединения.
func (m *mailbox) Lines() <-chan string {
	return m.out
}

// Done закрывается вместе с соединением.
func (m *mailbox) Done() <-chan struct{} {
	return m.done
}
