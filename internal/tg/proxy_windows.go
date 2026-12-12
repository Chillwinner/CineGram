//go:build windows

package tg

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

func detectSystemProxy() string {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(
		ctx,
		"reg", "query",
		`HKCU\Software\Microsoft\Windows\CurrentVersion\Internet Settings`,
		"/v", "ProxyEnable",
	).Output()
	if err != nil || !strings.Contains(string(out), "0x1") {
		return ""
	}
	out2, err := exec.CommandContext(
		ctx,
		"reg", "query",
		`HKCU\Software\Microsoft\Windows\CurrentVersion\Internet Settings`,
		"/v", "ProxyServer",
	).Output()
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(out2), "\n") {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "ProxyServer") {
			fields := strings.Fields(line)
			if len(fields) >= 3 {
				val := strings.TrimSpace(fields[len(fields)-1])
				if val != "" {
					if !strings.Contains(val, "://") {
						return "http://" + val
					}
					return val
				}
			}
		}
	}
	return ""
}
