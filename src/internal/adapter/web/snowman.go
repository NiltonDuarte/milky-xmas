package web

import (
	"io"
	"net/http"
	"strings"

	"github.com/NiltonDuarte/milky-xmas/src/internal/adapter/gifttext"
	"github.com/NiltonDuarte/milky-xmas/src/internal/app"
	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

const snowmanUsage = "Use /snowman build [part=option ...], /snowman view [player], or /snowman options."

// replySnowman handles the text version of the builder. The local chat has no picture, so the
// choices are named, and the parts are picked with "part=option" words.
func replySnowman(w http.ResponseWriter, r *http.Request, service app.Service, args []string) {
	if len(args) == 0 {
		http.Error(w, snowmanUsage, http.StatusBadRequest)
		return
	}
	member := app.Member{ServerID: fixtureServerID, UserID: fixtureUserID}
	switch args[0] {
	case "options":
		sheet, err := service.ViewSnowman(r.Context(), member)
		if err != nil {
			http.Error(w, gifttext.SnowmanUnavailable, http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		io.WriteString(w, gifttext.SnowmanChoices(sheet.Found))
	case gifttext.SnowmanView:
		if len(args) > 2 {
			http.Error(w, snowmanUsage, http.StatusBadRequest)
			return
		}
		target, name, self := member, "You", true
		if len(args) == 2 {
			target, name, self = app.Member{ServerID: fixtureServerID, UserID: args[1]}, args[1], args[1] == fixtureUserID
		}
		sheet, err := service.ViewSnowman(r.Context(), target)
		if err != nil {
			http.Error(w, gifttext.SnowmanUnavailable, http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		if !sheet.Saved {
			io.WriteString(w, gifttext.SnowmanNone(name, self))
			return
		}
		io.WriteString(w, gifttext.SnowmanOf(name, sheet.Snowman))
	case gifttext.SnowmanBuild:
		sheet, err := service.ViewSnowman(r.Context(), member)
		if err != nil {
			http.Error(w, gifttext.SnowmanUnavailable, http.StatusInternalServerError)
			return
		}
		draft := sheet.Snowman
		for _, word := range args[1:] {
			part, option, ok := strings.Cut(word, "=")
			if _, known := core.FindSnowmanOption(core.SnowmanPart(part), option); !ok || !known {
				http.Error(w, "Unknown choice "+word+". See /snowman options.", http.StatusBadRequest)
				return
			}
			draft = draft.With(core.SnowmanPart(part), option)
		}
		built, err := service.BuildSnowman(r.Context(), member, draft)
		if err != nil {
			if reply := gifttext.SnowmanRejection(err); reply != "" {
				http.Error(w, reply, http.StatusBadRequest)
				return
			}
			http.Error(w, gifttext.SnowmanUnavailable, http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		io.WriteString(w, gifttext.SnowmanSaved(built)+"\n"+gifttext.SnowmanParts(built.Snowman))
	default:
		http.Error(w, snowmanUsage, http.StatusBadRequest)
	}
}
