package giftstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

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
