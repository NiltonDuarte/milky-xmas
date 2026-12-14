package giftstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/NiltonDuarte/milky-xmas/src/internal/app"
	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

// LoadSnowman returns the member's snowman, or false when they have not built one.
func (s *SQLite) LoadSnowman(ctx context.Context, member app.Member) (core.Snowman, bool, error) {
	var payload []byte
	err := s.db.QueryRowContext(ctx, "SELECT payload FROM snowmen WHERE server_id = ? AND user_id = ?", member.ServerID, member.UserID).Scan(&payload)
	if errors.Is(err, sql.ErrNoRows) {
		return core.Snowman{}, false, nil
	}
	if err != nil {
		return core.Snowman{}, false, err
	}
	var snowman core.Snowman
	err = json.Unmarshal(payload, &snowman)
	return snowman, err == nil, err
}

// LoadSnowmanItems returns the items the member found in gifts.
func (s *SQLite) LoadSnowmanItems(ctx context.Context, member app.Member) (core.SnowmanItems, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT part, option FROM snowman_items WHERE server_id = ? AND user_id = ?", member.ServerID, member.UserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	found := core.SnowmanItems{}
	for rows.Next() {
		var part, option string
		if err := rows.Scan(&part, &option); err != nil {
			return nil, err
		}
		found[core.SnowmanItem{Part: core.SnowmanPart(part), Option: option}] = true
	}
	return found, rows.Err()
}

// saveSnowman keeps the snowman of a saved change, inside the same transaction.
func saveSnowman(ctx context.Context, writer playerWriter, update app.GiftUpdate) error {
	for _, item := range update.SnowmanItems {
		if _, err := writer.ExecContext(ctx, `
			INSERT OR IGNORE INTO snowman_items (server_id, user_id, part, option) VALUES (?, ?, ?, ?)
		`, update.Member.ServerID, update.Member.UserID, string(item.Part), item.Option); err != nil {
			return err
		}
	}
	if update.Snowman == nil {
		return nil
	}
	payload, err := json.Marshal(update.Snowman)
	if err != nil {
		return err
	}
	_, err = writer.ExecContext(ctx, `
		INSERT INTO snowmen (server_id, user_id, payload) VALUES (?, ?, ?)
		ON CONFLICT (server_id, user_id) DO UPDATE SET payload = excluded.payload
	`, update.Member.ServerID, update.Member.UserID, payload)
	return err
}
