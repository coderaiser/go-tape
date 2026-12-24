package main

import (
	"os"
	"os/signal"
	"path/filepath"
	"sync/atomic"

	"golang.org/x/term"
)

type interrupt struct {
	dir     string
	signals chan os.Signal
	stopped atomic.Bool
	active  bool
}

func isInteractive() bool {
	if os.Getenv("KEYPRESS") == "1" {
		return true
	}
	ci := os.Getenv("CI")
	return ci != "1" && ci != "true" && term.IsTerminal(int(os.Stdin.Fd()))
}

func watchInterrupt(active bool) (*interrupt, error) {
	dir, err := os.MkdirTemp("", "tape-stop-*")
	if err != nil {
		return nil, err
	}
	i := &interrupt{dir: dir, signals: make(chan os.Signal, 1), active: active}
	if !active {
		return i, nil
	}
	signal.Notify(i.signals, os.Interrupt)
	go func() {
		for range i.signals {
			i.stop()
		}
	}()
	return i, nil
}

func (i *interrupt) path() string {
	return filepath.Join(i.dir, "stop")
}

func (i *interrupt) stop() {
	i.stopped.Store(true)
	_ = os.WriteFile(i.path(), nil, 0o600)
}

func (i *interrupt) close() {
	signal.Stop(i.signals)
	close(i.signals)
	_ = os.RemoveAll(i.dir)
}
