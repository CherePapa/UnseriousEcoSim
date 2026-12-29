//go:build !windows

package discordrpc

import (
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
)

// dialDiscord подключается к локальному Discord через unix-сокет
// $XDG_RUNTIME_DIR|$TMPDIR|/tmp/discord-ipc-N (Linux/macOS).
func dialDiscord() (io.ReadWriteCloser, error) {
	base := os.Getenv("XDG_RUNTIME_DIR")
	if base == "" {
		base = os.Getenv("TMPDIR")
	}
	if base == "" {
		base = "/tmp"
	}
	dirs := []string{
		base,
		filepath.Join(base, "app", "com.discordapp.Discord"),
		filepath.Join(base, "snap.discord"),
		filepath.Join(base, ".flatpak", "com.discordapp.Discord", "xdg-run"),
	}
	for _, dir := range dirs {
		for i := 0; i < 10; i++ {
			path := filepath.Join(dir, fmt.Sprintf("discord-ipc-%d", i))
			conn, err := net.Dial("unix", path)
			if err == nil {
				return conn, nil
			}
		}
	}
	return nil, errNoDiscord
}
