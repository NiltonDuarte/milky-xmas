package discord

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/NiltonDuarte/milky-xmas/src/internal/app"
	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
	"github.com/bwmarrin/discordgo"
)

func fireBot(t *testing.T, member app.Member, coal int64) (bot, *fixtureStore) {
	t.Helper()
	store := &fixtureStore{}
	seedSnowman(t, store, member, core.GiftRecord{Aura: 12, Inventory: core.Inventory{Coal: coal}})
	tuning := core.DefaultTuning()
	tuning.Flame.StartLevel = 50
	service := app.NewService(store, time.Now, func(int) int { return 0 }).WithTuning(tuning)
	return bot{guildID: member.ServerID, service: service, flame: service.NewFlame(&app.MemoryFlameStore{})}, store
}

func festivalCommand() discordgo.InteractionData {
	return discordgo.ApplicationCommandInteractionData{
		CommandType: discordgo.ChatApplicationCommand, Name: "fire",
		Options: []*discordgo.ApplicationCommandInteractionDataOption{{Type: discordgo.ApplicationCommandOptionSubCommand, Name: "festival"}},
	}
}

func pressFire(t *testing.T, b bot, member app.Member, data discordgo.MessageComponentInteractionData, beforeAck func()) []snowmanRequest {
	t.Helper()
	interaction := snowmanInteraction(member, discordgo.InteractionMessageComponent, data)
	interaction.Message = &discordgo.Message{ID: "panel"}
	return runSnowman(t, b, interaction, beforeAck)
}

func fireButton(id string) discordgo.MessageComponentInteractionData {
	return discordgo.MessageComponentInteractionData{CustomID: id, ComponentType: discordgo.ButtonComponent}
}

func chooseInMenu(id string, bot bool) discordgo.MessageComponentInteractionData {
	return discordgo.MessageComponentInteractionData{
		CustomID: firePickID, ComponentType: discordgo.UserSelectMenuComponent, Values: []string{id},
		Resolved: discordgo.MessageComponentInteractionDataResolved{
			Users:   map[string]*discordgo.User{id: {ID: id, Bot: bot}},
			Members: map[string]*discordgo.Member{id: {}},
		},
	}
}

func channelPosts(requests []snowmanRequest) []snowmanRequest {
	var posts []snowmanRequest
	for _, request := range requests {
		if strings.Contains(request.line, "/channels/") {
			posts = append(posts, request)
		}
	}
	return posts
}

func TestFireCommandHasOnlyTheFestival(t *testing.T) {
	command := fireCommand()
	if command.Name != "fire" || len(command.Options) != 1 || command.Options[0].Name != "festival" || len(command.Options[0].Options) != 0 {
		t.Fatalf("command = %+v", command)
	}
}

func TestFestivalAcknowledgesPrivatelyThenShowsThePanel(t *testing.T) {
	member := app.Member{ServerID: "200", UserID: "400"}
	b, store := fireBot(t, member, 5)
	requests := runSnowman(t, b, snowmanInteraction(member, discordgo.InteractionApplicationCommand, festivalCommand()), func() {
		if record, _ := store.Load(t.Context(), member); record.Inventory.Coal != 5 {
			t.Errorf("Coal = %d before the acknowledgement, want 5", record.Inventory.Coal)
		}
	})
	if len(requests) != 2 || !strings.Contains(requests[0].body, `"flags":64`) || len(channelPosts(requests)) != 0 {
		t.Fatalf("requests = %+v, want a private acknowledgement and one edit", requests)
	}
	body := requests[1].body
	feed, menu, dedicate := strings.Index(body, "Feed the flame"), strings.Index(body, firePickID), strings.Index(body, "Dedicate to someone")
	if feed < 0 || menu < feed || dedicate < menu {
		t.Errorf("the panel must show Feed the flame, then the menu, then Dedicate to someone:\n%s", body)
	}
	for _, want := range []string{"The Demon's Flame", "50%", fireFeedID + fireNobody, fireDedicateID + fireNobody, `"disabled":true`} {
		if !strings.Contains(body, want) {
			t.Errorf("the panel does not show %q:\n%s", want, body)
		}
	}
	if record, _ := store.Load(t.Context(), member); record.Inventory.Coal != 5 {
		t.Errorf("opening the festival spent Coal: %d", record.Inventory.Coal)
	}
}

func TestFeedTheFlameAcknowledgesBeforeSpendingAndEditsThePanel(t *testing.T) {
	member := app.Member{ServerID: "200", UserID: "400"}
	b, store := fireBot(t, member, 5)
	requests := pressFire(t, b, member, fireButton(fireFeedID+fireNobody), func() {
		if record, _ := store.Load(t.Context(), member); record.Inventory.Coal != 5 {
			t.Errorf("Coal = %d before the acknowledgement, want 5", record.Inventory.Coal)
		}
	})
	if len(requests) != 2 || !strings.Contains(requests[0].body, `"type":6`) || len(channelPosts(requests)) != 0 {
		t.Fatalf("requests = %+v, want an update acknowledgement and one edit", requests)
	}
	for _, want := range []string{"You threw 1 Coal into the flame! +5%", "55%", fireFeedID + fireNobody, "Feed the flame"} {
		if !strings.Contains(requests[1].body, want) {
			t.Errorf("the panel does not show %q:\n%s", want, requests[1].body)
		}
	}
	if record, _ := store.Load(t.Context(), member); record.Inventory.Coal != 4 || record.Aura != 12 {
		t.Errorf("player = %+v, want 4 Coal and the aura still 12", record)
	}
	if !strings.Contains(requests[1].body, fireFeedID+fireNobody+":1:5") || !strings.Contains(requests[1].body, firePickID+":1:5") {
		t.Errorf("the panel does not remember the Coal thrown:\n%s", requests[1].body)
	}
	again := pressFire(t, b, member, fireButton(fireFeedID+fireNobody+":1:5"), func() {})
	if !strings.Contains(again[1].body, "You threw 2 Coal into the flame! +10%") {
		t.Errorf("the second press does not add up:\n%s", again[1].body)
	}
	for left, body := range map[string]string{"4 Coal": requests[1].body, "3 Coal": again[1].body} {
		flame, receipt, button := strings.Index(body, "The Demon's Flame"), strings.Index(body, "You have **"+left+"** left"), strings.Index(body, fireFeedID)
		if receipt < flame || button < receipt {
			t.Errorf("the receipt with %s left must be between the flame and the button:\n%s", left, body)
		}
	}
}

func TestFeedingRefusalsStayInThePanelWithItsButtons(t *testing.T) {
	member := app.Member{ServerID: "200", UserID: "400"}
	b, store := fireBot(t, member, 0)
	requests := pressFire(t, b, member, fireButton(fireFeedID+fireNobody), func() {})
	if len(requests) != 2 || !strings.Contains(requests[1].body, "You have no Coal to burn.") || !strings.Contains(requests[1].body, fireFeedID+fireNobody) {
		t.Fatalf("requests = %+v, want the reason and the buttons", requests)
	}
	if record, _ := store.Load(t.Context(), member); record.Inventory.Coal != 0 {
		t.Errorf("Coal = %d", record.Inventory.Coal)
	}
}

func TestChoosingAPlayerBurnsNothingAndTurnsDedicateOn(t *testing.T) {
	member := app.Member{ServerID: "200", UserID: "400"}
	b, store := fireBot(t, member, 5)
	requests := pressFire(t, b, member, chooseInMenu("600", false), func() {})
	if len(requests) != 2 || len(channelPosts(requests)) != 0 {
		t.Fatalf("requests = %+v", requests)
	}
	body := requests[1].body
	if !strings.Contains(body, fireDedicateID+"600") || !strings.Contains(body, fireFeedID+"600") || !strings.Contains(body, `"default_values":[{"id":"600","type":"user"}]`) || strings.Contains(body, `"disabled":true`) {
		t.Errorf("the panel does not keep the choice with Dedicate on:\n%s", body)
	}
	if record, _ := store.Load(t.Context(), member); record.Inventory.Coal != 5 {
		t.Errorf("choosing a player spent Coal: %d", record.Inventory.Coal)
	}
}

func TestChoosingYourselfOrABotIsRefusedAndTheChoiceIsNotKept(t *testing.T) {
	member := app.Member{ServerID: "200", UserID: "400"}
	b, _ := fireBot(t, member, 5)
	for name, data := range map[string]discordgo.MessageComponentInteractionData{"yourself": chooseInMenu("400", false), "a bot": chooseInMenu("500", true)} {
		requests := pressFire(t, b, member, data, func() {})
		if len(requests) != 2 || len(channelPosts(requests)) != 0 || !strings.Contains(requests[1].body, "Choose another player") {
			t.Errorf("choosing %s: requests = %+v", name, requests)
			continue
		}
		if !strings.Contains(requests[1].body, fireDedicateID+fireNobody) || !strings.Contains(requests[1].body, `"disabled":true`) {
			t.Errorf("choosing %s kept the choice:\n%s", name, requests[1].body)
		}
	}
	notInServer := discordgo.MessageComponentInteractionData{CustomID: firePickID, ComponentType: discordgo.UserSelectMenuComponent, Values: []string{"700"}}
	if requests := pressFire(t, b, member, notInServer, func() {}); len(requests) != 2 || !strings.Contains(requests[1].body, "Choose another player") {
		t.Errorf("choosing somebody who is not in the server: requests = %+v", requests)
	}
}

func TestFeedingKeepsTheChosenPlayer(t *testing.T) {
	member := app.Member{ServerID: "200", UserID: "400"}
	b, _ := fireBot(t, member, 5)
	requests := pressFire(t, b, member, fireButton(fireFeedID+"600"), func() {})
	if len(requests) != 2 || !strings.Contains(requests[1].body, fireDedicateID+"600") || strings.Contains(requests[1].body, `"disabled":true`) {
		t.Errorf("feeding lost the chosen player:\n%v", requests)
	}
}

func TestDedicateBurnsOneCoalAndPostsOnceNamingOnlyTwoPlayers(t *testing.T) {
	member := app.Member{ServerID: "200", UserID: "400"}
	b, store := fireBot(t, member, 5)
	requests := pressFire(t, b, member, fireButton(fireDedicateID+"600"), func() {
		if record, _ := store.Load(t.Context(), member); record.Inventory.Coal != 5 {
			t.Errorf("Coal = %d before the acknowledgement, want 5", record.Inventory.Coal)
		}
	})
	if len(requests) != 3 || !strings.Contains(requests[0].body, `"type":6`) {
		t.Fatalf("requests = %+v, want an acknowledgement, a post and an edit", requests)
	}
	post := requests[1]
	if !strings.HasPrefix(post.line, "POST /api/v9/channels/900/messages") ||
		!strings.Contains(post.body, `\u003c@400\u003e threw 1 Coal into the demon's flame and dedicated it to \u003c@600\u003e!`) ||
		!strings.Contains(post.body, `"users":["400","600"]`) || !strings.Contains(post.body, "55%") {
		t.Errorf("channel post = %+v", post)
	}
	if !strings.Contains(requests[2].body, `1 Coal dedicated to \u003c@600\u003e`) || !strings.Contains(requests[2].body, fireDedicateID+"600") {
		t.Errorf("private panel = %+v", requests[2])
	}
	if record, _ := store.Load(t.Context(), member); record.Inventory.Coal != 4 || record.Aura != 12 {
		t.Errorf("player = %+v, want 4 Coal and the aura still 12", record)
	}
}

func TestDedicatingWithoutCoalPostsNothing(t *testing.T) {
	member := app.Member{ServerID: "200", UserID: "400"}
	b, _ := fireBot(t, member, 0)
	requests := pressFire(t, b, member, fireButton(fireDedicateID+"600"), func() {})
	if len(requests) != 2 || len(channelPosts(requests)) != 0 || !strings.Contains(requests[1].body, "You have no Coal to burn.") {
		t.Errorf("requests = %+v", requests)
	}
}

func TestDedicationThatCannotBePostedSaysSoButTheCoalBurned(t *testing.T) {
	member := app.Member{ServerID: "200", UserID: "400"}
	b, store := fireBot(t, member, 5)
	session, err := discordgo.New("Bot fixture")
	if err != nil {
		t.Fatal(err)
	}
	var requests []snowmanRequest
	session.Client.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
		body, _ := io.ReadAll(r.Body)
		requests = append(requests, snowmanRequest{line: r.Method + " " + r.URL.Path, body: string(body)})
		switch {
		case strings.Contains(r.URL.Path, "/callback"):
			return fakeResponse(http.StatusNoContent, ""), nil
		case strings.Contains(r.URL.Path, "/channels/"):
			return fakeResponse(http.StatusForbidden, `{"message":"Missing Access","code":50001}`), nil
		}
		return fakeResponse(http.StatusOK, `{"id":"1"}`), nil
	})
	interaction := snowmanInteraction(member, discordgo.InteractionMessageComponent, fireButton(fireDedicateID+"600"))
	b.handleInteraction(session, &discordgo.InteractionCreate{Interaction: interaction})
	last := requests[len(requests)-1]
	if !strings.Contains(last.line, "/messages/@original") || !strings.Contains(last.body, "couldn't post it in this channel") || !strings.Contains(last.body, fireDedicateID+"600") {
		t.Errorf("last request = %+v, want the panel to say it could not post and keep its buttons", last)
	}
	if record, _ := store.Load(t.Context(), member); record.Inventory.Coal != 4 {
		t.Errorf("Coal = %d, want the Coal burned", record.Inventory.Coal)
	}
}

func TestAfterTheEventThePanelHasNoButtons(t *testing.T) {
	member := app.Member{ServerID: "200", UserID: "400"}
	store := &fixtureStore{}
	seedSnowman(t, store, member, core.GiftRecord{Inventory: core.Inventory{Coal: 5}})
	tuning := core.DefaultTuning()
	tuning.Flame.EventEnd = time.Now().Add(-time.Hour)
	service := app.NewService(store, time.Now, func(int) int { return 0 }).WithTuning(tuning)
	b := bot{guildID: member.ServerID, service: service, flame: service.NewFlame(&app.MemoryFlameStore{})}
	for name, requests := range map[string][]snowmanRequest{
		"opening": runSnowman(t, b, snowmanInteraction(member, discordgo.InteractionApplicationCommand, festivalCommand()), func() {}),
		"feeding": pressFire(t, b, member, fireButton(fireFeedID+fireNobody), func() {}),
	} {
		if len(requests) != 2 || !strings.Contains(requests[1].body, "final state") || strings.Contains(requests[1].body, "fire:") {
			t.Errorf("%s after the event: requests = %+v, want the final state and no buttons", name, requests)
		}
	}
	if record, _ := store.Load(t.Context(), member); record.Inventory.Coal != 5 {
		t.Errorf("Coal = %d, want it kept", record.Inventory.Coal)
	}
}

func TestFestivalButtonsOfAnUnknownIDAreOutOfDate(t *testing.T) {
	member := app.Member{ServerID: "200", UserID: "400"}
	b, _ := fireBot(t, member, 5)
	for _, id := range []string{"fire:unknown", fireDedicateID + fireNobody, "fire:pick", fireFeedID + "0:x:5", fireFeedID + "0:1"} {
		requests := pressFire(t, b, member, fireButton(id), func() {})
		if len(requests) != 2 || !strings.Contains(requests[1].body, "out of date") {
			t.Errorf("%s: requests = %+v", id, requests)
		}
	}
}

// pictureBot draws a fake picture and records the stage it was asked for.
func pictureBot(t *testing.T, member app.Member, startLevel int) (bot, *[]core.FlameStage) {
	t.Helper()
	store := &fixtureStore{}
	seedSnowman(t, store, member, core.GiftRecord{Inventory: core.Inventory{Coal: 5}})
	tuning := core.DefaultTuning()
	tuning.Flame.StartLevel = startLevel
	service := app.NewService(store, time.Now, func(int) int { return 0 }).WithTuning(tuning)
	var stages []core.FlameStage
	return bot{guildID: member.ServerID, service: service, flame: service.NewFlame(&app.MemoryFlameStore{}),
		flameArt: func(stage core.FlameStage) ([]byte, error) {
			stages = append(stages, stage)
			return []byte("PNG-OF-STAGE"), nil
		}}, &stages
}

func TestFestivalShowsThePictureOfTheFlamesStage(t *testing.T) {
	member := app.Member{ServerID: "200", UserID: "400"}
	b, stages := pictureBot(t, member, 98)
	requests := runSnowman(t, b, snowmanInteraction(member, discordgo.InteractionApplicationCommand, festivalCommand()), func() {})
	if len(requests) != 2 || !strings.Contains(requests[1].body, "attachment://festival.png") || !strings.Contains(requests[1].body, "PNG-OF-STAGE") {
		t.Fatalf("the panel does not carry the picture: %+v", requests)
	}
	if len(*stages) != 1 || (*stages)[0] != core.FlameRoaring {
		t.Fatalf("stages drawn = %v, want the roaring picture for a flame at 98%%", *stages)
	}
	// Feeding takes the flame to 100%, so the panel now shows the full picture.
	requests = pressFire(t, b, member, fireButton(fireFeedID+fireNobody), func() {})
	if got := *stages; len(got) != 2 || got[1] != core.FlameFull {
		t.Fatalf("stages drawn = %v, want roaring then full", got)
	}
	if !strings.Contains(requests[1].body, "attachment://festival.png") {
		t.Errorf("the edited panel does not carry the new picture:\n%s", requests[1].body)
	}
}

func TestDedicationPostShowsThePicture(t *testing.T) {
	member := app.Member{ServerID: "200", UserID: "400"}
	b, stages := pictureBot(t, member, 50)
	requests := pressFire(t, b, member, fireButton(fireDedicateID+"600"), func() {})
	posts := channelPosts(requests)
	if len(posts) != 1 || !strings.Contains(posts[0].body, "attachment://festival.png") || !strings.Contains(posts[0].body, "PNG-OF-STAGE") {
		t.Fatalf("the channel post does not carry the picture: %+v", posts)
	}
	if len(*stages) == 0 || (*stages)[0] != core.FlameSteady {
		t.Errorf("stages drawn = %v, want the steady picture for the post", *stages)
	}
}

func TestFestivalWorksWithoutPictures(t *testing.T) {
	member := app.Member{ServerID: "200", UserID: "400"}
	b, _ := fireBot(t, member, 5) // No art function.
	requests := runSnowman(t, b, snowmanInteraction(member, discordgo.InteractionApplicationCommand, festivalCommand()), func() {})
	if len(requests) != 2 || strings.Contains(requests[1].body, "attachment://") {
		t.Errorf("requests = %+v, want a panel without a picture", requests)
	}
}

func TestThePanelKeepsTheCoalThrownThroughAChoiceADedicationAndARefusal(t *testing.T) {
	member := app.Member{ServerID: "200", UserID: "400"}
	b, _ := fireBot(t, member, 1)
	choice := chooseInMenu("600", false)
	choice.CustomID = firePickID + ":2:10"
	if body := pressFire(t, b, member, choice, func() {})[1].body; !strings.Contains(body, fireDedicateID+"600:2:10") {
		t.Errorf("choosing a player lost the Coal thrown:\n%s", body)
	}
	requests := pressFire(t, b, member, fireButton(fireDedicateID+"600:2:10"), func() {})
	if post := channelPosts(requests)[0].body; !strings.Contains(post, "threw 1 Coal into") {
		t.Errorf("the post must name only the dedicated Coal:\n%s", post)
	}
	if body := requests[2].body; !strings.Contains(body, "You threw 3 Coal into the flame! +15%") {
		t.Errorf("the dedication does not add up:\n%s", body)
	}
	if body := pressFire(t, b, member, fireButton(fireFeedID+"600:3:15"), func() {})[1].body; !strings.Contains(body, "You have no Coal") || !strings.Contains(body, fireFeedID+"600:3:15") {
		t.Errorf("a refusal lost the Coal thrown:\n%s", body)
	}
}

func TestTheGuideRanksEverybodyAfterAcknowledging(t *testing.T) {
	member := app.Member{ServerID: "200", UserID: "400"}
	b, _ := fireBot(t, member, 5)
	acknowledged := false
	store := &guideFlames{load: func() (core.Flame, error) {
		if !acknowledged {
			t.Error("the flame was read before the acknowledgement")
		}
		return core.Flame{Level: 50, Since: time.Now(), Burned: map[string]int64{"1": 9, "2": 8, "3": 7, "4": 6, "5": 5}}, nil
	}}
	b.flame = b.service.NewFlame(store)
	pick := discordgo.MessageComponentInteractionData{CustomID: guideTopicID, ComponentType: discordgo.SelectMenuComponent, Values: []string{"demon"}}
	requests := pressFire(t, b, member, pick, func() { acknowledged = true })
	if len(requests) != 2 || !strings.Contains(requests[1].body, `5. \u003c@5\u003e · 5 Coal`) {
		t.Fatalf("requests = %+v, want the fifth player in the guide", requests)
	}
	store.load = func() (core.Flame, error) { return core.Flame{}, errors.New("down") }
	requests = pressFire(t, b, member, pick, func() {})
	if len(requests) != 2 || !strings.Contains(requests[1].body, "Could not load the ranking") || !strings.Contains(requests[1].body, "Feed the flame") {
		t.Errorf("a failed read: requests = %+v, want the topic with a note", requests)
	}
}

type guideFlames struct{ load func() (core.Flame, error) }

func (store *guideFlames) LoadFlame(context.Context, string) (core.Flame, int64, error) {
	flame, err := store.load()
	return flame, 1, err
}

func (store *guideFlames) SaveFlame(context.Context, string, int64, core.Flame) (bool, error) {
	return false, errors.New("the guide must not save")
}
