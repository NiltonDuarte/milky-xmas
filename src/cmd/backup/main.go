// Command backup writes a checked copy of the bot's database to a new file.
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/NiltonDuarte/milky-xmas/src/internal/adapter/giftstore"
)

func main() {
	source := strings.TrimSpace(os.Getenv("MILKY_GIFT_DB"))
	if source == "" || len(os.Args) != 2 {
		log.Fatal("usage: MILKY_GIFT_DB=<database> backup <new file>")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := giftstore.Backup(ctx, source, os.Args[1]); err != nil {
		log.Fatal(err)
	}
}
