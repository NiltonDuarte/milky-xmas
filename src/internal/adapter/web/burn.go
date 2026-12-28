package web

import (
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/NiltonDuarte/milky-xmas/src/internal/adapter/gifttext"
	"github.com/NiltonDuarte/milky-xmas/src/internal/app"
	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

// replyFire answers /fire festival, /fire festival feed and /fire festival dedicate <player>. The local
// chat has no buttons or menu, so "feed" and "dedicate" stand in for them, and the reply is for the
// player only: a dedication is not posted anywhere.
func replyFire(w http.ResponseWriter, r *http.Request, flame *app.Flame, args []string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	mention := func(userID string) string { return userID }
	member := app.Member{ServerID: fixtureServerID, UserID: fixtureUserID}
	if len(args) == 0 || args[0] != gifttext.FireFestival {
		http.Error(w, fireUsage, http.StatusBadRequest)
		return
	}
	switch {
	case len(args) == 1:
		current, err := flame.View(r.Context(), member.ServerID)
		if err != nil {
			http.Error(w, gifttext.BurnUnavailable, http.StatusInternalServerError)
			return
		}
		io.WriteString(w, gifttext.Flame(current, flame.Rules(), flame.Now(), mention))
	case len(args) == 2 && args[1] == gifttext.FireFeed:
		burn(w, r, flame, member, "", mention)
	case len(args) == 3 && args[1] == gifttext.FireDedicate:
		if player := args[2]; player == member.UserID || strings.EqualFold(player, "bot") {
			io.WriteString(w, gifttext.ChooseAnotherPlayer)
			return
		}
		burn(w, r, flame, member, args[2], mention)
	default:
		http.Error(w, fireUsage, http.StatusBadRequest)
	}
}

const fireUsage = "Use /fire festival, /fire festival feed or /fire festival dedicate <player>."

// burn throws 1 Coal into the flame and writes what the player sees. dedicatedTo is the player's name, or empty.
func burn(w http.ResponseWriter, r *http.Request, flame *app.Flame, member app.Member, dedicatedTo string, mention func(string) string) {
	current, burning, err := flame.Burn(r.Context(), member, 1)
	switch {
	case err == nil:
		io.WriteString(w, gifttext.Burned(burning, dedicatedTo, current, flame.Rules(), flame.Now(), mention))
	case errors.Is(err, core.ErrFlameEventOver):
		io.WriteString(w, strings.Join(gifttext.FlameEventOverBlocks(current, flame.Rules(), flame.Now(), mention), "\n"))
	default:
		if reply := gifttext.BurnRejection(err, flame.Rules()); reply != "" {
			io.WriteString(w, reply)
			return
		}
		http.Error(w, gifttext.BurnUnavailable, http.StatusInternalServerError)
	}
}

// guideWithRanking is the player guide with everybody who burned Coal under the demon's topic.
func guideWithRanking(r *http.Request, flame *app.Flame) func(string, core.Tuning) ([]string, bool) {
	return func(topic string, tuning core.Tuning) ([]string, bool) {
		blocks, ok := gifttext.Guide(topic, tuning)
		if !ok || topic != gifttext.GuideDemon {
			return blocks, ok
		}
		current, err := flame.View(r.Context(), fixtureServerID)
		if err != nil {
			return append(blocks, gifttext.FlameRankingUnavailable), true
		}
		return append(blocks, gifttext.FlameRanking(current, func(userID string) string { return userID })), true
	}
}
