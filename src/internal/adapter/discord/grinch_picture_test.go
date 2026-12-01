package discord

import (
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
	"github.com/bwmarrin/discordgo"
)

func TestGrinchPictureMessageIsEditedOnlyWhenThePictureChanges(t *testing.T) {
	session, err := discordgo.New("Bot fixture")
	if err != nil {
		t.Fatal(err)
	}
	var panel, picture string
	session.Client.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
		data, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		switch {
		case strings.HasSuffix(r.URL.Path, "/messages/m"):
			panel = string(data)
		case strings.HasSuffix(r.URL.Path, "/messages/p"):
			picture = string(data)
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		return fakeResponse(http.StatusOK, `{"id":"1"}`), nil
	})
	display := grinchDisplay{session, "400", core.DefaultTuning().Grinch, &shownPicture{}, nil}
	display.shown.set("p", grinchImageName)
	for _, step := range []struct {
		phase  core.GrinchPhase
		image  string
		upload bool
	}{
		{core.GrinchLobby, "grinch.jpg", false},
		{core.GrinchSnowballs, "grinchfight.webp", true},
		{core.GrinchSnowballs, "grinchfight.webp", false},
		{core.GrinchDefense, "grinchdefense.gif", true},
		{core.GrinchDefense, "grinchdefense.gif", false},
		{core.GrinchAttack, "grinchfight.webp", true},
		{core.GrinchFinalAttack, "grinchfinal.jpg", true},
		{core.GrinchFinalAttack, "grinchfinal.jpg", false},
	} {
		state := fightWithPlayers(step.phase, 1)
		state.MessageID, state.PictureID, picture = "m", "p", ""
		if err := display.Update(t.Context(), state); err != nil {
			t.Fatal(err)
		}
		if panel == "" || strings.Contains(panel, "attachment://") {
			t.Errorf("%s: the text message = %s", step.phase, panel)
		}
		if edited := picture != ""; edited != step.upload {
			t.Errorf("%s: picture message edited %v, want %v", step.phase, edited, step.upload)
		}
		if step.upload && (!strings.Contains(picture, "attachment://"+step.image) || !strings.Contains(picture, `filename="`+step.image+`"`)) {
			t.Errorf("%s: picture message does not carry %s", step.phase, step.image)
		}
	}
}

func TestGrinchPictureMessageIsRemovedWhenItWouldMislead(t *testing.T) {
	for _, tt := range []struct {
		name    string
		phase   core.GrinchPhase
		denied  bool
		removed bool
	}{
		{"cancelled", core.GrinchCancelled, false, true},
		{"the Grinch survived and nothing can be uploaded", core.GrinchEscaped, true, true},
		{"the group won and nothing can be uploaded", core.GrinchWon, true, false},
	} {
		session, err := discordgo.New("Bot fixture")
		if err != nil {
			t.Fatal(err)
		}
		removed := false
		session.Client.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
			switch {
			case r.Method == http.MethodDelete && strings.HasSuffix(r.URL.Path, "/messages/p"):
				removed = true
				return fakeResponse(http.StatusNoContent, ""), nil
			case tt.denied && strings.HasSuffix(r.URL.Path, "/messages/p"):
				return fakeResponse(http.StatusForbidden, `{"message":"Missing Permissions","code":50013}`), nil
			}
			return fakeResponse(http.StatusOK, `{"id":"1"}`), nil
		})
		state := fightWithPlayers(tt.phase, 1)
		state.MessageID, state.PictureID, state.EndedAt = "m", "p", time.Now()
		if err := (grinchDisplay{session, "400", core.DefaultTuning().Grinch, nil, nil}).Update(t.Context(), state); err != nil || removed != tt.removed {
			t.Errorf("%s: removed %v, %v; want removed %v", tt.name, removed, err, tt.removed)
		}
	}
}

func TestGrinchAnnouncementWithoutItsButtonsRemovesThePicture(t *testing.T) {
	session, err := discordgo.New("Bot fixture")
	if err != nil {
		t.Fatal(err)
	}
	var requests []string
	session.Client.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
		requests = append(requests, r.Method)
		switch {
		case r.Method == http.MethodDelete:
			return fakeResponse(http.StatusNoContent, ""), nil
		case len(requests) == 1:
			return fakeResponse(http.StatusOK, `{"id":"p"}`), nil
		}
		return fakeResponse(http.StatusForbidden, `{"message":"Missing Permissions","code":50013}`), nil
	})
	announced, err := (grinchDisplay{session, "400", core.DefaultTuning().Grinch, &shownPicture{}, nil}).Announce(t.Context(), core.Grinch{ID: "g"})
	if want := []string{http.MethodPost, http.MethodPost, http.MethodDelete}; err == nil || announced.PictureID != "" || !slices.Equal(requests, want) {
		t.Fatalf("announce = %+v, %v after %q", announced, err, requests)
	}
}
