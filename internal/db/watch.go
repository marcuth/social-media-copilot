package db

import (
	"context"
	"database/sql"
	"time"
)

// WatchExternalChanges calls onChange whenever another connection commits to
// the database, such as the MCP server running in its own process. SQLite's
// data_version ignores the commits of the connection that reads it, so this
// relies on conn being the app's single connection. It blocks until ctx ends.
func WatchExternalChanges(ctx context.Context, conn *sql.DB, interval time.Duration, onChange func()) {
	read := func() (version int64, ok bool) {
		err := conn.QueryRowContext(ctx, `PRAGMA data_version`).Scan(&version)
		return version, err == nil
	}
	last, known := read()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		version, ok := read()
		if !ok {
			continue
		}
		if known && version != last {
			onChange()
		}
		last, known = version, true
	}
}
