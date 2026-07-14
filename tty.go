// Package vhs tty.go spawns the ttyd process.
// It runs on the specified port and is generally meant to run in the background
// so that other processes (go-rod) can connect to the tty.
//
// xterm.js is used for rendering the terminal and can be adjusted using the Set command.
//
// Set FontFamily "DejaVu Sans Mono"
// Set FontSize 12
// Set Padding 50
package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
)

// randomPort returns a random port number that is not in use.
func randomPort() int {
	addr, _ := net.Listen("tcp", ":0") //nolint:gosec,noctx
	_ = addr.Close()
	return addr.Addr().(*net.TCPAddr).Port
}

// buildTtyCmd builds the ttyd exec.Command on the given port.
func buildTtyCmd(ctx context.Context, port int, shell Shell, indexPath, renderer string) *exec.Cmd {
	args := []string{ //nolint:prealloc
		fmt.Sprintf("--port=%d", port),
		"--interface", "127.0.0.1",
		"--index", indexPath,
		"-t", "rendererType=" + renderer,
		"-t", "disableResizeOverlay=true",
		"-t", "enableSixel=true",
		"-t", "customGlyphs=true",
		"--once", // will allow one connection and exit
		"--writable",
	}

	args = append(args, shell.Command...)

	cmd := exec.CommandContext(ctx, "ttyd", args...)
	if shell.Env != nil {
		cmd.Env = append(shell.Env, os.Environ()...)
	}
	return cmd
}

func writeTtydIndex(input string, index []byte) (string, error) {
	indexPath := filepath.Join(input, "index.html")
	if err := os.WriteFile(indexPath, index, 0o600); err != nil {
		return "", fmt.Errorf("write ttyd index: %w", err)
	}
	return indexPath, nil
}
