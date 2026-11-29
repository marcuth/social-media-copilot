package db

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestWatchExternalChangesIgnoresOwnWrites(t *testing.T) {
	path := filepath.Join(t.TempDir(), "watch.db")
	app, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	other, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()

	ctx, cancel := context.WithCancel(context.Background())
	changes := make(chan struct{}, 10)
	done := make(chan struct{})
	go func() {
		defer close(done)
		WatchExternalChanges(ctx, app, 10*time.Millisecond, func() { changes <- struct{}{} })
	}()
	defer func() { cancel(); <-done }()
	time.Sleep(50 * time.Millisecond)

	const insert = `INSERT INTO app_settings (key, value) VALUES (?, 'v')`
	if _, err := app.Exec(insert, "own"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-changes:
		t.Fatal("a escrita do próprio app não deveria avisar")
	case <-time.After(100 * time.Millisecond):
	}

	if _, err := other.Exec(insert, "external"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-changes:
	case <-time.After(2 * time.Second):
		t.Fatal("a escrita externa não foi percebida")
	}
}
