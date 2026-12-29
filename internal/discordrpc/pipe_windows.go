//go:build windows

package discordrpc

import (
	"fmt"
	"io"
	"os"
	"syscall"
)

// dialDiscord подключается к локальному Discord через named pipe
// \\.\pipe\discord-ipc-0 … discord-ipc-9 (Windows).
func dialDiscord() (io.ReadWriteCloser, error) {
	for i := 0; i < 10; i++ {
		path := fmt.Sprintf(`\\.\pipe\discord-ipc-%d`, i)
		name, err := syscall.UTF16PtrFromString(path)
		if err != nil {
			continue
		}
		h, err := syscall.CreateFile(
			name,
			syscall.GENERIC_READ|syscall.GENERIC_WRITE,
			0,
			nil,
			syscall.OPEN_EXISTING,
			0,
			0,
		)
		if err != nil {
			continue
		}
		return os.NewFile(uintptr(h), path), nil
	}
	return nil, errNoDiscord
}
