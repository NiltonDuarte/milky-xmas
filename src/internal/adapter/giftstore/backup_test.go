package giftstore_test

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/NiltonDuarte/milky-xmas/src/internal/adapter/giftstore"
	"github.com/NiltonDuarte/milky-xmas/src/internal/app"
	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

func TestBackupWhileTheBotWrites(t *testing.T) {
	ctx, dir := t.Context(), t.TempDir()
	path := filepath.Join(dir, "gifts.sqlite")
	store, err := giftstore.OpenSQLite(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	save := func(user string) error {
		saved, err := store.Save(ctx, app.GiftUpdate{Member: app.Member{ServerID: "1", UserID: user}, Next: core.GiftRecord{Inventory: core.Inventory{Snowballs: 7}}})
		if err == nil && !saved {
			err = fmt.Errorf("player %s was not saved", user)
		}
		return err
	}
	if err := save("known"); err != nil {
		t.Fatal(err)
	}
	stop := make(chan struct{})
	var writers sync.WaitGroup
	writers.Go(func() {
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			default:
				if err := save(fmt.Sprint("player", i)); err != nil {
					t.Errorf("write during backup: %v", err)
					return
				}
			}
		}
	})
	for i := range 5 {
		copied := filepath.Join(dir, fmt.Sprintf("copy%d.sqlite", i))
		if err := giftstore.Backup(ctx, path, copied); err != nil {
			t.Fatalf("backup %d: %v", i, err)
		}
		if info, err := os.Stat(copied); err != nil || info.Mode().Perm() != 0o600 {
			t.Errorf("backup permissions = %v, %v", info, err)
		}
		restored, err := giftstore.OpenSQLite(ctx, copied)
		if err != nil {
			t.Fatal(err)
		}
		record, err := restored.Load(ctx, app.Member{ServerID: "1", UserID: "known"})
		if err != nil || record.Inventory.Snowballs != 7 {
			t.Errorf("restored player = %+v, %v", record, err)
		}
		restored.Close()
	}
	close(stop)
	writers.Wait()
}

func TestBackupFailures(t *testing.T) {
	ctx, dir := t.Context(), t.TempDir()
	path := filepath.Join(dir, "gifts.sqlite")
	store, err := giftstore.OpenSQLite(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	store.Close()
	write := func(name string, data []byte) string {
		file := filepath.Join(dir, name)
		if err := os.WriteFile(file, data, 0o600); err != nil {
			t.Fatal(err)
		}
		return file
	}
	damaged, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for i := 100; i < len(damaged); i++ {
		damaged[i] = 0xff
	}
	for _, test := range []struct{ name, source, destination string }{
		{"missing database", filepath.Join(dir, "none.sqlite"), filepath.Join(dir, "a.sqlite")},
		{"not a database", write("text", []byte("not a database, but long enough to look at")), filepath.Join(dir, "b.sqlite")},
		{"damaged database", write("damaged", damaged), filepath.Join(dir, "c.sqlite")},
		{"empty database", write("empty", nil), filepath.Join(dir, "d.sqlite")},
		{"missing directory", path, filepath.Join(dir, "none", "e.sqlite")},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := giftstore.Backup(ctx, test.source, test.destination); err == nil {
				t.Error("backup succeeded")
			}
			if _, err := os.Stat(test.destination); !os.IsNotExist(err) {
				t.Errorf("left a file behind: %v", err)
			}
		})
	}
	if _, err := os.Stat(filepath.Join(dir, "none.sqlite")); !os.IsNotExist(err) {
		t.Error("created the missing database")
	}
	existing := write("existing", []byte("keep"))
	if err := giftstore.Backup(ctx, path, existing); err == nil {
		t.Error("replaced an existing file")
	}
	if data, _ := os.ReadFile(existing); string(data) != "keep" {
		t.Errorf("existing file = %q", data)
	}
}
