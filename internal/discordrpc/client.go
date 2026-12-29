package discordrpc

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

// Client поддерживает соединение с локальным Discord и отправляет активность.
// Он не требует токенов и не использует ботов: только IPC-канал Discord.
type Client struct {
	clientID string
	dial     func() (io.ReadWriteCloser, error)

	updates chan struct{}
	stop    chan struct{}
	stopOne sync.Once

	mu          sync.Mutex
	activity    Activity
	hasActivity bool
	connected   bool

	startedAt time.Time
	nonce     atomic.Int64
}

// New создаёт клиент Rich Presence для приложения Discord с указанным client_id.
func New(clientID string) *Client {
	return &Client{
		clientID:  clientID,
		dial:      dialDiscord,
		updates:   make(chan struct{}, 1),
		stop:      make(chan struct{}),
		startedAt: time.Now(),
	}
}

// Set задаёт текущую активность. Если StartUnix не указан, используется время
// создания клиента (чтобы Discord показывал, сколько вы уже играете).
func (c *Client) Set(a Activity) {
	if a.StartUnix == 0 {
		a.StartUnix = c.startedAt.Unix()
	}
	a = sanitizeActivity(a)
	c.mu.Lock()
	changed := !c.hasActivity || c.activity != a
	c.activity = a
	c.hasActivity = true
	c.mu.Unlock()
	if changed {
		c.notify()
	}
}

// Clear убирает активность (играть перестали / вышли в меню).
func (c *Client) Clear() {
	c.mu.Lock()
	wasSet := c.hasActivity
	c.hasActivity = false
	c.mu.Unlock()
	if wasSet {
		c.notify()
	}
}

// Connected сообщает, установлено ли соединение с Discord и прошёл ли handshake.
func (c *Client) Connected() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.connected
}

// Close останавливает фоновую работу клиента и закрывает соединение.
func (c *Client) Close() {
	c.stopOne.Do(func() { close(c.stop) })
}

func (c *Client) notify() {
	select {
	case c.updates <- struct{}{}:
	default:
	}
}

func (c *Client) setConnected(v bool) {
	c.mu.Lock()
	c.connected = v
	c.mu.Unlock()
}

// Run держит соединение с Discord в фоне и переподключается, если Discord
// запустили позже игры или он перезапустился. Блокируется до Close().
func (c *Client) Run() {
	if c.clientID == "" {
		return
	}
	for {
		select {
		case <-c.stop:
			return
		default:
		}
		conn, err := c.dial()
		if err != nil {
			if !c.sleep(4 * time.Second) {
				return
			}
			continue
		}
		c.session(conn)
		_ = conn.Close()
		c.setConnected(false)
		if !c.sleep(2 * time.Second) {
			return
		}
	}
}

// sleep ждёт duration или сигнал остановки; возвращает false при остановке.
func (c *Client) sleep(d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-c.stop:
		return false
	case <-t.C:
		return true
	}
}

// session обслуживает одно подключение: handshake, ожидание READY и отправку
// активности при изменениях/по таймеру.
func (c *Client) session(conn io.ReadWriteCloser) {
	if err := writeFrame(conn, opHandshake, handshakePayload{Version: 1, ClientID: c.clientID}); err != nil {
		return
	}

	events := make(chan frame, 16)
	errCh := make(chan error, 1)
	done := make(chan struct{})
	defer close(done)
	go readLoop(conn, events, errCh, done)

	// Ждём READY (первый кадр после handshake), но не дольше 5 секунд.
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	ready := false
	for !ready {
		select {
		case <-c.stop:
			return
		case <-errCh:
			return
		case <-timer.C:
			return
		case f := <-events:
			switch f.Op {
			case opPing:
				_ = writeFrame(conn, opPong, json.RawMessage(f.Data))
			case opClose:
				return
			case opFrame:
				ready = true
			}
		}
	}
	c.setConnected(true)
	defer c.setConnected(false)

	var sent Activity
	hasSent := false
	send := func() bool {
		c.mu.Lock()
		a, has := c.activity, c.hasActivity
		c.mu.Unlock()
		if has {
			if hasSent && a == sent {
				return true
			}
			if err := c.sendActivity(conn, &a); err != nil {
				return false
			}
			sent, hasSent = a, true
			return true
		}
		if hasSent {
			if err := c.sendActivity(conn, nil); err != nil {
				return false
			}
			hasSent = false
		}
		return true
	}

	if !send() {
		return
	}
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-c.stop:
			// Аккуратно убираем активность перед выходом.
			_ = c.sendActivity(conn, nil)
			return
		case <-errCh:
			return
		case f := <-events:
			switch f.Op {
			case opPing:
				if err := writeFrame(conn, opPong, json.RawMessage(f.Data)); err != nil {
					return
				}
			case opClose:
				return
			}
		case <-c.updates:
			if !send() {
				return
			}
		case <-ticker.C:
			if !send() {
				return
			}
		}
	}
}

func (c *Client) sendActivity(w io.Writer, a *Activity) error {
	args := setActivityArgs{Pid: os.Getpid()}
	if a != nil {
		args.Activity = activityToRPC(*a)
	}
	payload := setActivityPayload{
		Cmd:   "SET_ACTIVITY",
		Args:  args,
		Nonce: fmt.Sprintf("%d-%d", os.Getpid(), c.nonce.Add(1)),
	}
	if err := writeFrame(w, opFrame, payload); err != nil {
		return err
	}
	return nil
}

// readLoop читает кадры из соединения и передаёт их в events; при ошибке
// отправляет её в errCh и завершается.
func readLoop(conn io.Reader, events chan<- frame, errCh chan<- error, done <-chan struct{}) {
	for {
		f, err := readFrame(conn)
		if err != nil {
			select {
			case errCh <- err:
			default:
			}
			return
		}
		select {
		case events <- f:
		case <-done:
			return
		}
	}
}

var errNoDiscord = errors.New("discordrpc: Discord IPC не найден (Discord не запущен?)")
