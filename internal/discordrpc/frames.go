// Package discordrpc реализует минимальный клиент Discord Rich Presence
// (локальный IPC Discord, без ботов и токенов): игра сообщает Discord, что
// пользователь в неё играет, а Discord показывает это в статусе и на серверах.
package discordrpc

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"unicode/utf8"
)

// Коды операций кадров Discord IPC.
const (
	opHandshake = 0
	opFrame     = 1
	opClose     = 2
	opPing      = 3
	opPong      = 4
)

// maxFrameSize — разумный предел размера входящего кадра.
const maxFrameSize = 1 << 20

// Activity — активность игры для Rich Presence.
type Activity struct {
	Details    string
	State      string
	LargeImage string
	LargeText  string
	SmallImage string
	SmallText  string
	StartUnix  int64
}

// frame — кадр протокола Discord IPC: opcode + JSON-полезная нагрузка.
type frame struct {
	Op   int32
	Data []byte
}

// writeFrame отправляет кадр: 4 байта opcode + 4 байта длины (little-endian) + JSON.
func writeFrame(w io.Writer, op int32, payload any) error {
	var data []byte
	if payload != nil {
		var err error
		data, err = json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("discordrpc: marshal: %w", err)
		}
	}
	header := make([]byte, 8)
	binary.LittleEndian.PutUint32(header[0:4], uint32(op))
	binary.LittleEndian.PutUint32(header[4:8], uint32(len(data)))
	if _, err := w.Write(header); err != nil {
		return err
	}
	if len(data) > 0 {
		if _, err := w.Write(data); err != nil {
			return err
		}
	}
	return nil
}

// readFrame читает один кадр Discord IPC.
func readFrame(r io.Reader) (frame, error) {
	header := make([]byte, 8)
	if _, err := io.ReadFull(r, header); err != nil {
		return frame{}, err
	}
	op := int32(binary.LittleEndian.Uint32(header[0:4]))
	length := binary.LittleEndian.Uint32(header[4:8])
	if length > maxFrameSize {
		return frame{}, errors.New("discordrpc: frame too large")
	}
	data := make([]byte, length)
	if length > 0 {
		if _, err := io.ReadFull(r, data); err != nil {
			return frame{}, err
		}
	}
	return frame{Op: op, Data: data}, nil
}

// truncateRunes обрезает строку до max рун (ограничение Discord на поля активности).
func truncateRunes(s string, max int) string {
	if max <= 0 || utf8.RuneCountInString(s) <= max {
		return s
	}
	runes := []rune(s)
	return string(runes[:max])
}

// bytesRunes — длина строки в рунах (для ограничения полей Discord в 128 байт).
func limitBytes(s string, max int) string {
	if len(s) <= max {
		return s
	}
	// Обрезаем по рунам, чтобы не разорвать UTF-8.
	runes := []rune(s)
	for len(string(runes)) > max && len(runes) > 0 {
		runes = runes[:len(runes)-1]
	}
	return string(runes)
}

// sanitizeActivity приводит строки к ограничениям Discord:
// details/state — до 128 байт, подписи ассетов — до 128 байт.
func sanitizeActivity(a Activity) Activity {
	a.Details = limitBytes(a.Details, 128)
	a.State = limitBytes(a.State, 128)
	a.LargeImage = limitBytes(a.LargeImage, 128)
	a.LargeText = limitBytes(a.LargeText, 128)
	a.SmallImage = limitBytes(a.SmallImage, 128)
	a.SmallText = limitBytes(a.SmallText, 128)
	return a
}

type handshakePayload struct {
	Version  int    `json:"v"`
	ClientID string `json:"client_id"`
}

type rpcTimestamps struct {
	Start int64 `json:"start,omitempty"`
}

type rpcAssets struct {
	LargeImage string `json:"large_image,omitempty"`
	LargeText  string `json:"large_text,omitempty"`
	SmallImage string `json:"small_image,omitempty"`
	SmallText  string `json:"small_text,omitempty"`
}

type rpcActivity struct {
	Details    string         `json:"details,omitempty"`
	State      string         `json:"state,omitempty"`
	Assets     *rpcAssets     `json:"assets,omitempty"`
	Timestamps *rpcTimestamps `json:"timestamps,omitempty"`
	Instance   bool           `json:"instance,omitempty"`
}

type setActivityArgs struct {
	Pid      int          `json:"pid"`
	Activity *rpcActivity `json:"activity"`
}

type setActivityPayload struct {
	Cmd   string          `json:"cmd"`
	Args  setActivityArgs `json:"args"`
	Nonce string          `json:"nonce"`
}

// activityToRPC переводит Activity в формат Discord.
func activityToRPC(a Activity) *rpcActivity {
	act := &rpcActivity{Details: a.Details, State: a.State}
	if a.LargeImage != "" || a.LargeText != "" || a.SmallImage != "" || a.SmallText != "" {
		act.Assets = &rpcAssets{
			LargeImage: a.LargeImage,
			LargeText:  a.LargeText,
			SmallImage: a.SmallImage,
			SmallText:  a.SmallText,
		}
	}
	if a.StartUnix > 0 {
		act.Timestamps = &rpcTimestamps{Start: a.StartUnix}
	}
	return act
}
