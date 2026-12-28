package giftstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

func (s *SQLite) LoadFlame(ctx context.Context, server string) (core.Flame, int64, error) {
	var flame core.Flame
	var revision int64
	var payload []byte
	err := s.db.QueryRowContext(ctx, "SELECT revision, payload FROM demon_flames WHERE server_id = ?", server).Scan(&revision, &payload)
	if errors.Is(err, sql.ErrNoRows) {
		return flame, 0, nil
	}
	if err != nil {
		return flame, 0, err
	}
	err = json.Unmarshal(payload, &flame)
	return flame, revision, err
}

func (s *SQLite) SaveFlame(ctx context.Context, server string, revision int64, flame core.Flame) (bool, error) {
	payload, err := json.Marshal(flame)
	if err != nil {
		return false, err
	}
	var result sql.Result
	if revision == 0 {
		result, err = s.db.ExecContext(ctx, "INSERT INTO demon_flames VALUES (?, 1, ?) ON CONFLICT(server_id) DO NOTHING", server, payload)
	} else {
		result, err = s.db.ExecContext(ctx, "UPDATE demon_flames SET revision = revision + 1, payload = ? WHERE server_id = ? AND revision = ?", payload, server, revision)
	}
	if err != nil {
		return false, err
	}
	rows, err := result.RowsAffected()
	return rows == 1, err
}

// flameRestart names the restart of the festival with the flame out, on December 28, 2026.
const flameRestart = "flame_restart_2026_12_28"

// RestartFlame puts the server's flame out and keeps who burned Coal. It runs once per server: later calls
// change nothing. A flame nobody has touched is left to start at the tuning's level. It reports whether it
// put a flame out.
func (s *SQLite) RestartFlame(ctx context.Context, server string, now time.Time) (bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	if first, err := startOneTimeJob(ctx, tx, flameRestart, server); err != nil || !first {
		return false, err
	}
	var payload []byte
	err = tx.QueryRowContext(ctx, "SELECT payload FROM demon_flames WHERE server_id = ?", server).Scan(&payload)
	if errors.Is(err, sql.ErrNoRows) {
		return false, tx.Commit()
	}
	if err != nil {
		return false, err
	}
	var flame core.Flame
	if err := json.Unmarshal(payload, &flame); err != nil {
		return false, err
	}
	flame.Level, flame.Since = 0, now
	if payload, err = json.Marshal(flame); err != nil {
		return false, err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE demon_flames SET revision = revision + 1, payload = ? WHERE server_id = ?", payload, server); err != nil {
		return false, err
	}
	return true, tx.Commit()
}
