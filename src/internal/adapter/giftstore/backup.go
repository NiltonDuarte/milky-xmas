package giftstore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
)

// Backup writes a complete, checked copy of the database at source to a new file at destination.
// It can run while the bot uses the database. A copy that fails is removed, and an existing file at
// destination is left alone.
func Backup(ctx context.Context, source, destination string) (err error) {
	if _, err := os.Stat(source); err != nil {
		return fmt.Errorf("find the database: %w", err)
	}
	if _, err := os.Lstat(destination); !errors.Is(err, os.ErrNotExist) {
		if err == nil {
			err = os.ErrExist
		}
		return fmt.Errorf("backup file %s: %w", destination, err)
	}
	live, err := openExisting(source)
	if err != nil {
		return err
	}
	defer live.Close()
	defer func() {
		if err != nil {
			os.Remove(destination)
		}
	}()
	if _, err := live.ExecContext(ctx, "VACUUM INTO ?", destination); err != nil {
		return fmt.Errorf("copy the database: %w", err)
	}
	if err := os.Chmod(destination, 0o600); err != nil {
		return fmt.Errorf("protect the backup: %w", err)
	}
	saved, err := openExisting(destination)
	if err != nil {
		return err
	}
	defer saved.Close()
	var result string
	if err := saved.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&result); err != nil {
		return fmt.Errorf("check the backup: %w", err)
	}
	if result != "ok" {
		return fmt.Errorf("check the backup: %s", result)
	}
	var tables int
	if err := saved.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_master WHERE name = 'gift_players'").Scan(&tables); err != nil {
		return fmt.Errorf("read the backup: %w", err)
	}
	if tables != 1 {
		return errors.New("the backup has no player table")
	}
	return nil
}

// openExisting opens a database without creating it or changing its schema.
func openExisting(path string) (*sql.DB, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	dsn := url.URL{Scheme: "file", Path: filepath.ToSlash(absolute), RawQuery: "mode=rw&_pragma=busy_timeout(5000)"}
	db, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	return db, nil
}
