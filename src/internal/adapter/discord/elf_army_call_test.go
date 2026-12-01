package discord

import (
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
	"github.com/bwmarrin/discordgo"
)

// serverWithElfs is a session that already knows the server's channel and, when given, its elfs role.
func serverWithElfs(t *testing.T, role string) *discordgo.Session {
	t.Helper()
	session, err := discordgo.New("Bot fixture")
	if err != nil {
		t.Fatal(err)
	}
	guild := &discordgo.Guild{ID: "200", Channels: []*discordgo.Channel{{ID: "400", GuildID: "200", Type: discordgo.ChannelTypeGuildText}}}
	if role != "" {
		guild.Roles = []*discordgo.Role{{ID: role, Name: "Elfs"}}
	}
	if err := session.State.GuildAdd(guild); err != nil {
		t.Fatal(err)
	}
	return session
}

func TestGrinchAnnouncementTagsTheElfsOnce(t *testing.T) {
	for _, role := range []string{"77", ""} {
		session := serverWithElfs(t, role)
		var bodies []string
		session.Client.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
			body, err := io.ReadAll(r.Body)
			if err != nil {
				t.Fatal(err)
			}
			bodies = append(bodies, string(body))
			return fakeResponse(http.StatusOK, `{"id":"1"}`), nil
		})
		display := grinchDisplay{session, "400", core.DefaultTuning().Grinch, &shownPicture{}, nil}
		if _, err := display.Announce(t.Context(), core.Grinch{ID: "g"}); err != nil || len(bodies) != 2 {
			t.Fatalf("announce: %v after %d messages", err, len(bodies))
		}
		tagged := strings.Contains(bodies[0], `\u003c@\u002677\u003e`) && strings.Contains(bodies[0], `"roles":["77"]`)
		if tagged != (role != "") {
			t.Errorf("role %q: the picture message tagged = %v", role, tagged)
		}
		if strings.Contains(bodies[1], `"roles"`) || strings.Contains(bodies[1], "The Grinch appeared") {
			t.Errorf("role %q: the text message tags the elfs again", role)
		}
	}
}

func TestElfRoleComesFromTheKnownServer(t *testing.T) {
	if role := elfRoleOf(serverWithElfs(t, "77"), "400"); role != "77" {
		t.Errorf("role = %q", role)
	}
	if role := elfRoleOf(serverWithElfs(t, "77"), "999"); role != "" {
		t.Errorf("an unknown channel gave role %q", role)
	}
}

func TestElfArmyCommandPostsTheButtonForModeratorsOnly(t *testing.T) {
	for _, tt := range []struct {
		name        string
		permissions int64
		posted      bool
		reply       string
	}{
		{"moderator", discordgo.PermissionManageMessages, true, "Posted the elf army button in <#400>."},
		{"player", 0, false, "You need Manage Messages or Manage Server permission"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			session := serverWithElfs(t, "77")
			var requests []string
			var button discordgo.MessageSend
			var reply string
			session.Client.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
				switch {
				case strings.HasSuffix(r.URL.Path, "/callback"):
					requests = append(requests, "acknowledge")
					return fakeResponse(http.StatusNoContent, ""), nil
				case strings.HasSuffix(r.URL.Path, "/roles"):
					requests = append(requests, "roles")
					return fakeResponse(http.StatusOK, `[{"id":"77","name":"elfs"}]`), nil
				case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/channels/400/messages"):
					requests = append(requests, "post")
					var body map[string]json.RawMessage
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
						t.Fatal(err)
					}
					button.Content = strings.Trim(string(body["content"]), `"`)
					if !strings.Contains(string(body["components"]), elfButtonID) {
						t.Errorf("no elf button in %s", body["components"])
					}
					return fakeResponse(http.StatusOK, `{"id":"1"}`), nil
				case strings.HasSuffix(r.URL.Path, "/@original"):
					var edit struct{ Content string }
					if err := json.NewDecoder(r.Body).Decode(&edit); err != nil {
						t.Fatal(err)
					}
					reply = edit.Content
					return fakeResponse(http.StatusOK, `{"id":"1"}`), nil
				}
				t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
				return nil, nil
			})
			bot{guildID: "200"}.handleElfArmy(session, &discordgo.Interaction{
				ID: "100", AppID: "200", GuildID: "200", ChannelID: "400", Token: "fake",
				Member: &discordgo.Member{Permissions: tt.permissions, User: &discordgo.User{ID: "50"}},
			}, nil)
			want := []string{"acknowledge"}
			if tt.posted {
				want = append(want, "roles", "post")
			}
			if !slices.Equal(requests, want) || !strings.Contains(reply, tt.reply) || (button.Content == elfArmyInvitation) != tt.posted {
				t.Errorf("requests %q, reply %q, posted %q", requests, reply, button.Content)
			}
		})
	}
}
