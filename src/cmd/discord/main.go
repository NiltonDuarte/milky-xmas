package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"os/signal"
	"runtime/debug"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/NiltonDuarte/milky-xmas/src/internal/adapter/discord"
	"github.com/NiltonDuarte/milky-xmas/src/internal/adapter/flameart"
	"github.com/NiltonDuarte/milky-xmas/src/internal/adapter/giftstore"
	"github.com/NiltonDuarte/milky-xmas/src/internal/adapter/logfile"
	"github.com/NiltonDuarte/milky-xmas/src/internal/adapter/snowmanart"
	"github.com/NiltonDuarte/milky-xmas/src/internal/adapter/tuningfile"
	"github.com/NiltonDuarte/milky-xmas/src/internal/app"
	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

// memoryLimit makes Go collect garbage before the bot reaches the 256 MB its production container allows
// (deploy/milky.sh). Without it, decoding pictures could pass that and the bot would be killed.
const memoryLimit = 200 << 20

// warmPictures decodes the snowman pictures and draws the festival's now, so the first player does not
// wait for them.
func warmPictures() {
	if err := snowmanart.Warm(); err != nil {
		log.Printf("Could not load the snowman pictures: %v", err)
	}
	if err := flameart.Warm(); err != nil {
		log.Printf("Could not draw the festival pictures: %v", err)
	}
}

func main() {
	debug.SetMemoryLimit(memoryLimit)
	token := strings.TrimSpace(os.Getenv("DISCORD_BOT_TOKEN"))
	if token == "" {
		log.Fatal("DISCORD_BOT_TOKEN is required")
	}

	guildID, err := configuredServer(os.Getenv)
	if err != nil {
		log.Fatal(err)
	}

	path := strings.TrimSpace(os.Getenv("MILKY_GIFT_DB"))
	if path == "" {
		log.Fatal("MILKY_GIFT_DB is required")
	}
	closeLog, err := logfile.Setup(strings.TrimSpace(os.Getenv(logfile.EnvVar)))
	if err != nil {
		log.Fatal(err)
	}
	defer closeLog()
	tuning, err := tuningfile.FromEnv()
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go warmPictures()
	if err := run(ctx, token, guildID, path, tuning); err != nil {
		log.Print(err)
		closeLog()
		os.Exit(1)
	}
}

// configuredServer reads the one Discord server this bot serves. It is required because bots that
// share a token would otherwise both answer in every server.
func configuredServer(getenv func(string) string) (string, error) {
	guildID := strings.TrimSpace(getenv("DISCORD_GUILD_ID"))
	if guildID == "" {
		if strings.TrimSpace(getenv("DISCORD_TEST_GUILD_ID")) != "" {
			return "", errors.New("DISCORD_TEST_GUILD_ID is now called DISCORD_GUILD_ID: rename it and start again")
		}
		return "", errors.New("DISCORD_GUILD_ID is required: set it to the ID of the Discord server this bot serves")
	}
	if id, err := strconv.ParseUint(guildID, 10, 64); err != nil || id == 0 {
		return "", errors.New("DISCORD_GUILD_ID must be a valid Discord server ID")
	}
	return guildID, nil
}

func run(ctx context.Context, token, guildID, path string, tuning core.Tuning) error {
	store, err := giftstore.OpenSQLite(ctx, path)
	if err != nil {
		return fmt.Errorf("open gift database: %w", err)
	}
	defer store.Close()
	// Once per server: the 🎁 picks of fights from before they gave gifts.
	if paid, err := store.PayOldGrinchGifts(ctx, guildID); err != nil {
		log.Printf("Pay the gifts of old Grinch fights: %v", err)
	} else if paid > 0 {
		log.Printf("Paid the gifts of old Grinch fights to %d players", paid)
	}
	// Once per server: the festival restarts with the flame out.
	if out, err := store.RestartFlame(ctx, guildID, time.Now().UTC()); err != nil {
		log.Printf("Restart the festival's flame: %v", err)
	} else if out {
		log.Print("Restarted the festival with the flame out")
	}

	service := app.NewService(store, time.Now, rand.IntN).WithTuning(tuning)
	return discord.Run(ctx, token, guildID, service, app.NewGuildSetup(store),
		func(server, scope string) *app.GrinchEncounter {
			return service.AuraEncounter(app.NewGrinchEncounter(store, server, scope, tuning.Grinch, time.Now, rand.IntN))
		}, service.RewardTree(app.NewTree(store, time.Now).WithRules(tuning.Tree)), service.NewFlame(store))
}
