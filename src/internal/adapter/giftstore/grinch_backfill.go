package giftstore

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/NiltonDuarte/milky-xmas/src/internal/app"
	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

// grinchGiftBackfill names the one-time payment of the 🎁 picks of fights that kept only points.
const grinchGiftBackfill = "grinch_gift_backfill"

// PayOldGrinchGifts puts in the stockings of the server the gifts its finished fights owe from
// before 🎁 picks paid gifts. It runs once per server: later calls change nothing and report 0.
// It returns how many players got gifts.
func (s *SQLite) PayOldGrinchGifts(ctx context.Context, server string) (int, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS one_time_jobs (
		name TEXT NOT NULL, server_id TEXT NOT NULL, at TEXT NOT NULL, PRIMARY KEY (name, server_id))`); err != nil {
		return 0, err
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO one_time_jobs (name, server_id, at)
		VALUES (?, ?, strftime('%Y-%m-%dT%H:%M:%fZ', 'now')) ON CONFLICT DO NOTHING`, grinchGiftBackfill, server)
	if err != nil {
		return 0, err
	}
	if added, err := result.RowsAffected(); err != nil || added == 0 {
		return 0, err
	}
	rows, err := tx.QueryContext(ctx, "SELECT payload FROM grinch_history WHERE server_id = ?", server)
	if err != nil {
		return 0, err
	}
	var fights []core.Grinch
	for rows.Next() {
		var payload []byte
		var fight core.Grinch
		if err := rows.Scan(&payload); err != nil {
			rows.Close()
			return 0, err
		}
		if err := json.Unmarshal(payload, &fight); err != nil {
			rows.Close()
			return 0, fmt.Errorf("read a finished fight: %w", err)
		}
		fights = append(fights, fight)
	}
	if err := rows.Close(); err != nil {
		return 0, err
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	owed := core.UnpaidGrinchGifts(fights)
	for user, gifts := range owed {
		member := app.Member{ServerID: server, UserID: user}
		previous, err := loadPlayer(ctx, tx, member)
		if err != nil {
			return 0, err
		}
		next := previous
		next.Inventory.Normal += gifts.Normal
		next.Inventory.Rare += gifts.Rare
		update := app.GiftUpdate{Member: member, Previous: previous, Next: next, Reason: app.ReasonGrinchBackfill}
		saved, err := savePlayer(ctx, tx, update)
		if err != nil {
			return 0, err
		}
		if !saved {
			return 0, fmt.Errorf("pay the gifts of %s: the stocking changed", user)
		}
		if err := recordHistory(ctx, tx, update, ""); err != nil {
			return 0, err
		}
	}
	return len(owed), tx.Commit()
}
