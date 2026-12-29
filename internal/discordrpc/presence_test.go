package discordrpc

import (
	"bytes"
	"encoding/json"
	"io"
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"
)

func TestFrameRoundTrip(t *testing.T) {
	var buf bytes.Buffer
	if err := writeFrame(&buf, opFrame, map[string]string{"hello": "мир"}); err != nil {
		t.Fatalf("writeFrame: %v", err)
	}
	f, err := readFrame(&buf)
	if err != nil {
		t.Fatalf("readFrame: %v", err)
	}
	if f.Op != opFrame {
		t.Errorf("op = %d, want %d", f.Op, opFrame)
	}
	var got map[string]string
	if err := json.Unmarshal(f.Data, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got["hello"] != "мир" {
		t.Errorf("payload = %v", got)
	}
}

func TestSanitizeLimits(t *testing.T) {
	long := strings.Repeat("хи", 200) // 400 байт
	a := sanitizeActivity(Activity{Details: long, State: long, LargeText: long})
	for name, s := range map[string]string{"details": a.Details, "state": a.State, "large": a.LargeText} {
		if len(s) > 128 {
			t.Errorf("%s length = %d bytes, want <= 128", name, len(s))
		}
		if !utf8.ValidString(s) {
			t.Errorf("%s is not valid UTF-8 after truncation", name)
		}
	}
}

func readActivityFrame(t *testing.T, conn net.Conn) setActivityPayload {
	t.Helper()
	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	f, err := readFrame(conn)
	if err != nil {
		t.Fatalf("readFrame: %v", err)
	}
	if f.Op != opFrame {
		t.Fatalf("op = %d, want frame", f.Op)
	}
	var p setActivityPayload
	if err := json.Unmarshal(f.Data, &p); err != nil {
		t.Fatalf("unmarshal activity: %v", err)
	}
	return p
}

func TestClientSessionOverPipe(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer serverConn.Close()

	c := New("1585384495022997810")
	c.startedAt = time.Unix(1700000000, 0)
	var dials int32
	c.dial = func() (io.ReadWriteCloser, error) {
		if atomic.AddInt32(&dials, 1) == 1 {
			return clientConn, nil
		}
		return nil, errNoDiscord
	}
	c.Set(Activity{Details: "Страна «Радан» · Каменный век", State: "День 7 · смех: 12"})

	runDone := make(chan struct{})
	go func() { c.Run(); close(runDone) }()

	// Мок Discord: читаем handshake.
	_ = serverConn.SetReadDeadline(time.Now().Add(3 * time.Second))
	hs, err := readFrame(serverConn)
	if err != nil {
		t.Fatalf("read handshake: %v", err)
	}
	if hs.Op != opHandshake {
		t.Fatalf("handshake op = %d, want %d", hs.Op, opHandshake)
	}
	var hp handshakePayload
	if err := json.Unmarshal(hs.Data, &hp); err != nil {
		t.Fatalf("handshake json: %v", err)
	}
	if hp.Version != 1 || hp.ClientID != "1585384495022997810" {
		t.Errorf("handshake = %+v", hp)
	}
	// Отвечаем READY.
	if err := writeFrame(serverConn, opFrame, map[string]any{"evt": "READY"}); err != nil {
		t.Fatalf("write READY: %v", err)
	}

	p := readActivityFrame(t, serverConn)
	if p.Cmd != "SET_ACTIVITY" || p.Args.Pid == 0 || p.Args.Activity == nil {
		t.Fatalf("unexpected activity payload: %+v", p)
	}
	if p.Args.Activity.Details != "Страна «Радан» · Каменный век" || p.Args.Activity.State != "День 7 · смех: 12" {
		t.Errorf("activity text = %+v", p.Args.Activity)
	}
	if p.Args.Activity.Timestamps == nil || p.Args.Activity.Timestamps.Start != 1700000000 {
		t.Errorf("timestamps = %+v, want start=1700000000", p.Args.Activity.Timestamps)
	}
	if !c.Connected() {
		t.Error("client must be connected after READY")
	}

	// Обновление активности доставляется через IPC.
	c.Set(Activity{Details: "Страна «Радан» · Бронзовый век", State: "День 8 · смех: 15"})
	p = readActivityFrame(t, serverConn)
	if p.Args.Activity == nil || p.Args.Activity.Details != "Страна «Радан» · Бронзовый век" {
		t.Fatalf("update not delivered: %+v", p.Args.Activity)
	}

	// Ping от Discord → Pong с тем же payload.
	if err := writeFrame(serverConn, opPing, map[string]any{"nonce": "abc"}); err != nil {
		t.Fatalf("write ping: %v", err)
	}
	var pong frame
	for {
		_ = serverConn.SetReadDeadline(time.Now().Add(3 * time.Second))
		f, err := readFrame(serverConn)
		if err != nil {
			t.Fatalf("read pong: %v", err)
		}
		if f.Op == opPong {
			pong = f
			break
		}
	}
	if !strings.Contains(string(pong.Data), "abc") {
		t.Errorf("pong payload = %s", pong.Data)
	}

	// Закрытие клиента убирает активность и завершает Run.
	c.Close()
	p = readActivityFrame(t, serverConn)
	if p.Args.Activity != nil {
		t.Errorf("closing must clear activity, got %+v", p.Args.Activity)
	}
	select {
	case <-runDone:
	case <-time.After(3 * time.Second):
		t.Fatal("Run did not stop after Close")
	}
	if c.Connected() {
		t.Error("client must be disconnected after Close")
	}
}
