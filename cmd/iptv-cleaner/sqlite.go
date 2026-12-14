package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const schema = "CREATE TABLE IF NOT EXISTS history (id TEXT PRIMARY KEY, success REAL NOT NULL CHECK(success BETWEEN 0 AND 1), latency REAL NOT NULL CHECK(latency>=0), samples INTEGER NOT NULL CHECK(samples BETWEEN 1 AND 1000000), seen INTEGER NOT NULL); CREATE TABLE IF NOT EXISTS state (id INTEGER PRIMARY KEY CHECK(id=1));"

type sqliteRow struct {
	ID      string
	Success float64
	Latency float64
	Samples int
	Seen    int64
}

func validHistoryKey(k string) bool {
	b, e := hex.DecodeString(k)
	return e == nil && len(b) == 32
}
func sqlite(ctx context.Context, path, sql string) ([]byte, error) {
	abs, e := filepath.Abs(path)
	if e != nil {
		return nil, e
	}
	// Restrict permissions on initial database creation. The state directory is private.
	f, e := os.OpenFile(abs, os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return nil, e
	}
	if e = f.Close(); e != nil {
		return nil, e
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := helper(ctx, "sqlite3", "-init", "/dev/null", "-batch", "-bail", "-json", "-cmd", ".timeout 5000", abs)
	cmd.Stdin = strings.NewReader(sql)
	out, e := cmd.Output()
	if e != nil {
		return nil, errors.New("SQLite operation failed")
	}
	if len(out) > 32<<20 {
		return nil, errors.New("SQLite output limit")
	}
	return out, nil
}
func loadSQLiteHistory(ctx context.Context, path, legacy string) (qualityHistory, error) {
	raw, e := sqlite(ctx, path, schema+" SELECT id FROM state LIMIT 1;")
	if e != nil {
		return nil, e
	}
	if len(bytes.TrimSpace(raw)) == 0 || string(bytes.TrimSpace(raw)) == "[]" {
		h, e := loadHistory(legacy)
		if e != nil {
			return nil, e
		}
		if e = saveSQLiteHistory(ctx, path, h); e != nil {
			return nil, e
		}
		return h, nil
	}
	raw, e = sqlite(ctx, path, "SELECT id, success, latency, samples, seen FROM history ORDER BY seen DESC LIMIT 40001;")
	if e != nil {
		return nil, e
	}
	var rows []sqliteRow
	if len(bytes.TrimSpace(raw)) != 0 && json.Unmarshal(raw, &rows) != nil {
		return nil, errors.New("invalid SQLite rows")
	}
	if len(rows) > 40000 {
		return nil, errors.New("history limit exceeded")
	}
	h := make(qualityHistory, len(rows))
	for _, r := range rows {
		if !validHistoryKey(r.ID) || r.Success < 0 || r.Success > 1 || r.Latency < 0 || r.Samples < 1 || r.Samples > 1000000 {
			return nil, errors.New("invalid SQLite observation")
		}
		h[r.ID] = observation{Success: r.Success, LatencyMS: r.Latency, Samples: r.Samples, LastSeen: time.Unix(r.Seen, 0).UTC()}
	}
	return h, nil
}
func saveSQLiteHistory(ctx context.Context, path string, h qualityHistory) error {
	if len(h) > 40000 {
		return errors.New("history limit exceeded")
	}
	var b strings.Builder
	b.WriteString(schema + " BEGIN IMMEDIATE; DELETE FROM history;")
	for k, v := range h {
		if !validHistoryKey(k) || math.IsNaN(v.Success) || math.IsInf(v.Success, 0) || math.IsNaN(v.LatencyMS) || math.IsInf(v.LatencyMS, 0) || v.Success < 0 || v.Success > 1 || v.LatencyMS < 0 || v.Samples < 1 || v.Samples > 1000000 {
			return errors.New("invalid history observation")
		}
		// Only validated hexadecimal IDs and numeric values enter SQL.
		fmt.Fprintf(&b, "INSERT INTO history VALUES('%s',%.17g,%.17g,%d,%d);", k, v.Success, v.LatencyMS, v.Samples, v.LastSeen.Unix())
	}
	b.WriteString("INSERT OR IGNORE INTO state VALUES(1); COMMIT;")
	_, e := sqlite(ctx, path, b.String())
	return e
}
