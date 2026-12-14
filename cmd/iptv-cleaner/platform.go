package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Android normally has no writable /tmp or system-wide resolv.conf. Use the
// app's private temporary directory and the NDK's libc resolver (CGO build).
func configurePlatform(c *config, platform string) {
	if platform == "android" {
		c.Workers = 2
		c.IntervalSeconds = 7200
	}
}

func prepareAndroid(dataDir string) error {
	dir := os.Getenv("TMPDIR")
	if dir == "" {
		private, err := filepath.Abs(filepath.Join(dataDir, "tmp"))
		if err != nil {
			return err
		}
		if err := os.MkdirAll(private, 0700); err != nil {
			return err
		}
		dir = private
	}
	if !filepath.IsAbs(dir) {
		return errors.New("absolute temporary directory required")
	}
	file, err := os.CreateTemp(dir, ".iptv-*")
	if err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		os.Remove(file.Name())
		return err
	}
	if err := os.Remove(file.Name()); err != nil {
		return err
	}
	if err := os.Setenv("TMPDIR", dir); err != nil {
		return err
	}
	return os.Setenv("SQLITE_TMPDIR", dir)
}

// Preserve the execution environment required by Termux, not our API key.
func helper(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.WaitDelay = 2 * time.Second
	cmd.Env = []string{}
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "IPTV_TOKEN=") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	return cmd
}

// Keep the configurable network worker count independent of the hard
// concurrent decoder budget. Both ffprobe and ffmpeg run under one permit.
var androidMediaSlots = make(chan struct{}, 2)

func mediaPermit(ctx context.Context) (func(), error) {
	if runtime.GOOS != "android" {
		return func() {}, nil
	}
	select {
	case androidMediaSlots <- struct{}{}:
		return func() { <-androidMediaSlots }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
