//go:build !windows

package tg

func detectSystemProxy() string {
	return ""
}
