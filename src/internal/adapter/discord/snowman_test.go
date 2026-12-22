package discord

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/NiltonDuarte/milky-xmas/src/internal/adapter/giftfixture"
	"github.com/NiltonDuarte/milky-xmas/src/internal/app"
	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
	"github.com/bwmarrin/discordgo"
)

func TestSnowmanDraftTravelsInTheComponentID(t *testing.T) {
	draft := core.Snowman{Eyes: "lashes", Nose: "reindeer", Mouth: "smile", Arms: "hooves", Buttons: "fur", Ground: "grass", Hat: "horns"}
	code := encodeDraft(draft)
	if got, ok := decodeDraft(code); !ok || got != draft {
		t.Fatalf("draft %q came back as %+v, %v", code, got, ok)
	}
	if got, _ := decodeDraft(encodeDraft(core.DefaultSnowman())); got != core.DefaultSnowman() {
		t.Fatalf("default = %+v", got)
	}
	for _, bad := range []string{"", "000", "00000000", "0000009", "000000x"} {
		if _, ok := decodeDraft(bad); ok {
			t.Errorf("%q was accepted", bad)
		}
	}
	// Every component ID must stay within Discord's 100 characters, with the longest part name.
	if id := snowmanSaveID + string(bodyStep) + ":" + code; len(id) > 100 {
		t.Errorf("id %q is %d characters", id, len(id))
	}
}

func TestSnowmanCommandOffersBuildAndView(t *testing.T) {
	command := snowmanCommand()
	if command.Name != "snowman" || len(command.Options) != 2 || command.Options[0].Name != "build" || command.Options[1].Name != "view" {
		t.Fatalf("command = %+v", command)
	}
	if option := command.Options[1].Options[0]; option.Name != "player" || option.Required {
		t.Fatalf("player option = %+v", option)
	}
}

type snowmanRequest struct {
	line string
	body string
}

// runSnowman sends the interaction and returns the requests the bot made. The first one must be the
// acknowledgement, made before the store is used: check runs inside it.
func runSnowman(t *testing.T, b bot, interaction *discordgo.Interaction, beforeAck func()) []snowmanRequest {
	t.Helper()
	session, err := discordgo.New("Bot fixture")
	if err != nil {
		t.Fatal(err)
	}
	var requests []snowmanRequest
	session.Client.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
		body, _ := io.ReadAll(r.Body)
		requests = append(requests, snowmanRequest{line: r.Method + " " + r.URL.Path, body: string(body)})
		if len(requests) == 1 {
			beforeAck()
			return fakeResponse(http.StatusNoContent, ""), nil
		}
		return fakeResponse(http.StatusOK, `{"id":"1"}`), nil
	})
	b.handleInteraction(session, &discordgo.InteractionCreate{Interaction: interaction})
	if len(requests) == 0 || !strings.Contains(requests[0].line, "/callback") {
		t.Fatalf("first request = %+v, want the acknowledgement", requests)
	}
	return requests
}

func snowmanInteraction(member app.Member, kind discordgo.InteractionType, data discordgo.InteractionData) *discordgo.Interaction {
	return &discordgo.Interaction{
		ID: "300", AppID: "100", Token: "fixture-token", GuildID: member.ServerID, ChannelID: "900", Type: kind,
		Member: &discordgo.Member{User: &discordgo.User{ID: member.UserID, Username: "player"}},
		Data:   data,
	}
}

func snowmanCommandData(sub string, options ...*discordgo.ApplicationCommandInteractionDataOption) discordgo.InteractionData {
	return discordgo.ApplicationCommandInteractionData{
		CommandType: discordgo.ChatApplicationCommand, Name: "snowman",
		Options: []*discordgo.ApplicationCommandInteractionDataOption{{Type: discordgo.ApplicationCommandOptionSubCommand, Name: sub, Options: options}},
	}
}

func seedSnowman(t *testing.T, store *fixtureStore, member app.Member, record core.GiftRecord) {
	t.Helper()
	if saved, err := store.Save(t.Context(), app.GiftUpdate{Member: member, Next: record}); err != nil || !saved {
		t.Fatalf("seed = %v, %v", saved, err)
	}
}

type fixtureStore = giftfixture.Store

func TestSnowmanBuildMeetsAnnaFirstAndThenOpensTheBuilder(t *testing.T) {
	store := &fixtureStore{}
	member := app.Member{ServerID: "200", UserID: "400"}
	seedSnowman(t, store, member, core.GiftRecord{Inventory: core.Inventory{Snowballs: 7}})
	b := bot{guildID: member.ServerID, service: app.NewService(store, time.Now, func(int) int { return 0 }).WithTuning(priceFive())}
	press := func(id string) []snowmanRequest {
		return runSnowman(t, b, snowmanInteraction(member, discordgo.InteractionMessageComponent,
			discordgo.MessageComponentInteractionData{CustomID: id, ComponentType: discordgo.ButtonComponent}), func() {})
	}

	// Without a snowman, the command shows Anna asking, with the two answers below the picture.
	requests := runSnowman(t, b, snowmanInteraction(member, discordgo.InteractionApplicationCommand, snowmanCommandData("build")), func() {
		if _, found, _ := store.LoadSnowman(t.Context(), member); found {
			t.Error("a snowman was built before the acknowledgement")
		}
	})
	if len(requests) != 2 || !strings.HasPrefix(requests[1].line, "PATCH") {
		t.Fatalf("requests = %+v", requests)
	}
	body := requests[1].body
	for _, want := range []string{"attachment://build-a-snowman.gif", "YES!", "Go away, Anna!", snowmanIntroYesID, snowmanIntroAwayID} {
		if !strings.Contains(body, want) {
			t.Errorf("the introduction does not show %q", want)
		}
	}
	if strings.Contains(body, "snowman:pick:") {
		t.Error("the builder showed before the player answered")
	}
	if gallery, buttons := strings.Index(body, "MediaGallery"), strings.Index(body, "YES!"); gallery > 0 && buttons < gallery {
		t.Errorf("the buttons (at %d) should come after the picture (at %d)", buttons, gallery)
	}

	// Sending Anna away changes the picture and leaves one button.
	requests = press(snowmanIntroAwayID)
	if len(requests) != 2 {
		t.Fatalf("away requests = %+v", requests)
	}
	body = requests[1].body
	for _, want := range []string{"attachment://okay-bye.gif", "I was kidding!", snowmanIntroKiddingID} {
		if !strings.Contains(body, want) {
			t.Errorf("after Go away the box does not show %q", want)
		}
	}
	if strings.Contains(body, "YES!") || strings.Contains(body, "Go away, Anna!") || strings.Contains(body, "snowman:pick:") {
		t.Error("the first answers or the builder are still on screen")
	}

	// Both YES! and I was kidding! open the builder on a bare snowman, on its first page.
	for _, id := range []string{snowmanIntroYesID, snowmanIntroKiddingID} {
		requests = press(id)
		if len(requests) != 2 || !strings.HasPrefix(requests[1].line, "PATCH") {
			t.Fatalf("%s requests = %+v", id, requests)
		}
		body = requests[1].body
		for _, want := range []string{
			"Build for 5 Snowballs", "snowman:pick:hat:0000000", "snowman:pick:eyes:0000000", "snowman:pick:nose:0000000", "snowman:pick:mouth:0000000",
			"snowman:page:body:0000000", "snowman:build:face:0000000", "No hat", "Coal eyes", "Santa hat", "Carrot", "Smile",
			"Building costs 5 Snowballs and you have 7", "Open gifts for a chance to find a new item.", "attachment://snowman.jpg",
		} {
			if !strings.Contains(body, want) {
				t.Errorf("%s: the builder does not show %q", id, want)
			}
		}
		if strings.Contains(body, "snowman:pick:arms:") || strings.Contains(body, "snowman:pick:ground:") {
			t.Errorf("%s: the body menus are on the first page", id)
		}
		if menus, text := strings.Index(body, "snowman:pick:hat:"), strings.Index(body, "Building costs"); menus < 0 || text < 0 || menus > text {
			t.Errorf("the menus (at %d) should come before the text (at %d)", menus, text)
		}
	}
	if _, found, _ := store.LoadSnowman(t.Context(), member); found {
		t.Error("opening the builder saved a snowman")
	}
}

func TestSnowmanBuildOpensTheBuilderDirectlyForAPlayerWithASnowman(t *testing.T) {
	store := &fixtureStore{}
	member := app.Member{ServerID: "200", UserID: "400"}
	seedSnowman(t, store, member, core.GiftRecord{Inventory: core.Inventory{Snowballs: 7}})
	b := bot{guildID: member.ServerID, service: app.NewService(store, time.Now, func(int) int { return 0 }).WithTuning(priceFive())}
	if _, err := b.service.BuildSnowman(t.Context(), member, core.DefaultSnowman().With(core.SnowmanEyes, "coal")); err != nil {
		t.Fatal(err)
	}
	requests := runSnowman(t, b, snowmanInteraction(member, discordgo.InteractionApplicationCommand, snowmanCommandData("build")), func() {})
	if len(requests) != 2 || strings.Contains(requests[1].body, "Anna") || !strings.Contains(requests[1].body, "Save changes") || !strings.Contains(requests[1].body, "snowman:build:face:0100000") {
		t.Fatalf("requests = %+v", requests)
	}
}

func TestSnowmanBuilderMenusRedrawTheDraftAndRefuseOtherListsItems(t *testing.T) {
	store := &fixtureStore{}
	member := app.Member{ServerID: "200", UserID: "400"}
	seedSnowman(t, store, member, core.GiftRecord{Inventory: core.Inventory{Snowballs: 7}})
	store.GrantSnowmanItems(member, core.SnowmanItem{Part: core.SnowmanHat, Option: "santa"}, core.SnowmanItem{Part: core.SnowmanHat, Option: "antlers"})
	b := bot{guildID: member.ServerID, service: app.NewService(store, time.Now, func(int) int { return 0 }).WithTuning(priceFive())}
	press := func(id string, values ...string) []snowmanRequest {
		kind := discordgo.SelectMenuComponent
		if len(values) == 0 {
			kind = discordgo.ButtonComponent
		}
		return runSnowman(t, b, snowmanInteraction(member, discordgo.InteractionMessageComponent,
			discordgo.MessageComponentInteractionData{CustomID: id, ComponentType: kind, Values: values}), func() {})
	}
	uploaded := func(request snowmanRequest) bool { return strings.Contains(request.body, "filename=\"snowman.jpg\"") }

	// Choosing the Santa hat changes the draft: the hat is the first part, so its digit is 1. The new
	// picture is sent.
	requests := press("snowman:pick:hat:0000000", "santa")
	if len(requests) != 2 || !strings.Contains(requests[1].body, "snowman:build:face:1000000") || !strings.Contains(requests[1].body, "Santa hat") || !uploaded(requests[1]) {
		t.Fatalf("option choice = %+v", requests)
	}
	// An item not found in a gift yet is refused, and the draft stays. The picture is not sent again.
	requests = press("snowman:pick:hat:1000000", "devil")
	if len(requests) != 2 || !strings.Contains(requests[1].body, "snowman:build:face:1000000") || !strings.Contains(requests[1].body, "You have not found the devil horns yet.") || uploaded(requests[1]) {
		t.Fatalf("locked choice = %+v", requests)
	}
	// A neutral player cannot choose the angel horns. The draft stays and the reason is shown.
	requests = press("snowman:pick:hat:1000000", "angel")
	if len(requests) != 2 || !strings.Contains(requests[1].body, "snowman:build:face:1000000") || !strings.Contains(requests[1].body, "Only the Nice list can wear the angel horns.") {
		t.Fatalf("angel horns choice = %+v", requests)
	}
	// Choosing no hat leaves the head bare.
	requests = press("snowman:pick:hat:1000000", "none")
	if len(requests) != 2 || !strings.Contains(requests[1].body, "snowman:build:face:0000000") {
		t.Fatalf("no hat = %+v", requests)
	}
	// A body part belongs to the second page.
	requests = press("snowman:pick:arms:1000000", "branches")
	if len(requests) != 2 || !strings.Contains(requests[1].body, "snowman:build:body:1000100") || !strings.Contains(requests[1].body, "snowman:pick:ground:") || strings.Contains(requests[1].body, "snowman:pick:hat:") {
		t.Fatalf("arms choice = %+v", requests)
	}
	// An ID this bot never wrote is answered, not crashed on. So is the old group menu.
	for _, id := range []string{"snowman:pick:hat:zzz", "snowman:pick:head:0000000", "snowman:opt:hat:0000000"} {
		requests = press(id, "santa")
		if len(requests) != 2 || !strings.Contains(requests[1].body, "out of date") {
			t.Fatalf("stale builder %s = %+v", id, requests)
		}
	}
}

func TestSnowmanBuilderPagesChangeNothingButTheMenusAndKeepThePicture(t *testing.T) {
	store := &fixtureStore{}
	member := app.Member{ServerID: "200", UserID: "400"}
	seedSnowman(t, store, member, core.GiftRecord{Inventory: core.Inventory{Snowballs: 7}})
	b := bot{guildID: member.ServerID, service: app.NewService(store, time.Now, func(int) int { return 0 }).WithTuning(priceFive())}
	press := func(id string) []snowmanRequest {
		return runSnowman(t, b, snowmanInteraction(member, discordgo.InteractionMessageComponent,
			discordgo.MessageComponentInteractionData{CustomID: id, ComponentType: discordgo.ButtonComponent}), func() {})
	}

	requests := press("snowman:page:body:1000000")
	if len(requests) != 2 {
		t.Fatalf("requests = %+v", requests)
	}
	body := requests[1].body
	for _, want := range []string{
		"snowman:pick:arms:1000000", "snowman:pick:buttons:1000000", "snowman:pick:ground:1000000", "snowman:page:face:1000000", "snowman:build:body:1000000",
		"Bare feet", "Bare chest", "No arms", "Elf boots", "attachment://snowman.jpg",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("the body page does not show %q", want)
		}
	}
	if strings.Contains(body, "snowman:pick:hat:") || strings.Contains(body, "filename=\"snowman.jpg\"") {
		t.Error("the face menus are on the body page, or the picture was sent again")
	}
	if requests = press("snowman:page:face:1000000"); len(requests) != 2 || !strings.Contains(requests[1].body, "snowman:pick:hat:1000000") || !strings.Contains(requests[1].body, "snowman:page:body:1000000") {
		t.Fatalf("back to the face = %+v", requests)
	}
	if requests = press("snowman:page:other:1000000"); len(requests) != 2 || !strings.Contains(requests[1].body, "out of date") {
		t.Fatalf("unknown page = %+v", requests)
	}
}

func TestSnowmanSaveChargesOnceAnnouncesTheFirstBuildOnly(t *testing.T) {
	store := &fixtureStore{}
	member := app.Member{ServerID: "200", UserID: "400"}
	seedSnowman(t, store, member, core.GiftRecord{Inventory: core.Inventory{Snowballs: 7}})
	store.GrantSnowmanItems(member, core.SnowmanItem{Part: core.SnowmanHat, Option: "santa"}, core.SnowmanItem{Part: core.SnowmanHat, Option: "antlers"})
	b := bot{guildID: member.ServerID, service: app.NewService(store, time.Now, func(int) int { return 0 }).WithTuning(priceFive())}
	save := func(code string, before func()) []snowmanRequest {
		return runSnowman(t, b, snowmanInteraction(member, discordgo.InteractionMessageComponent,
			discordgo.MessageComponentInteractionData{CustomID: "snowman:build:" + code, ComponentType: discordgo.ButtonComponent}), before)
	}

	requests := save("face:1000000", func() {
		if record, _ := store.Load(t.Context(), member); record.Inventory.Snowballs != 7 {
			t.Errorf("charged before the acknowledgement: %+v", record.Inventory)
		}
	})
	if len(requests) != 3 || requests[1].line != "POST /api/v9/channels/900/messages" || !strings.HasPrefix(requests[2].line, "PATCH") {
		t.Fatalf("first build requests = %+v", requests)
	}
	if !strings.Contains(requests[1].body, `@400\u003e built a snowman!`) || strings.Contains(requests[1].body, "sent") {
		t.Errorf("the announcement does not tag the player: %.300q", requests[1].body)
	}
	if record, _ := store.Load(t.Context(), member); record.Inventory.Snowballs != 2 {
		t.Fatalf("snowballs = %d, want 2", record.Inventory.Snowballs)
	}
	if snowman, _, _ := store.LoadSnowman(t.Context(), member); snowman.Hat != "santa" {
		t.Fatalf("saved = %+v", snowman)
	}

	// A change is free, stays private, and offers to show the snowman.
	requests = save("body:2000000", func() {})
	if len(requests) != 2 || !strings.HasPrefix(requests[1].line, "PATCH") || !strings.Contains(requests[1].body, "snowman:show") || !strings.Contains(requests[1].body, "That was free.") {
		t.Fatalf("change requests = %+v", requests)
	}
	if record, _ := store.Load(t.Context(), member); record.Inventory.Snowballs != 2 {
		t.Fatalf("snowballs after a change = %d, want 2", record.Inventory.Snowballs)
	}

	// The button posts the snowman to the channel.
	requests = runSnowman(t, b, snowmanInteraction(member, discordgo.InteractionMessageComponent,
		discordgo.MessageComponentInteractionData{CustomID: "snowman:show", ComponentType: discordgo.ButtonComponent}), func() {})
	if len(requests) != 3 || requests[1].line != "POST /api/v9/channels/900/messages" || !strings.Contains(requests[1].body, `@400\u003e's snowman`) {
		t.Fatalf("show requests = %+v", requests)
	}
}

func TestSnowmanSaveWithoutEnoughSnowballsShowsTheReasonAndChargesNothing(t *testing.T) {
	store := &fixtureStore{}
	member := app.Member{ServerID: "200", UserID: "400"}
	seedSnowman(t, store, member, core.GiftRecord{Inventory: core.Inventory{Snowballs: 2, YellowSnowballs: 30}})
	b := bot{guildID: member.ServerID, service: app.NewService(store, time.Now, func(int) int { return 0 }).WithTuning(priceFive())}
	requests := runSnowman(t, b, snowmanInteraction(member, discordgo.InteractionMessageComponent,
		discordgo.MessageComponentInteractionData{CustomID: "snowman:build:face:0000000", ComponentType: discordgo.ButtonComponent}), func() {})
	if len(requests) != 2 || !strings.Contains(requests[1].body, "A snowman costs 5 Snowballs and you have 2.") {
		t.Fatalf("requests = %+v", requests)
	}
	if _, found, _ := store.LoadSnowman(t.Context(), member); found {
		t.Error("a snowman was saved")
	}
}

func TestSnowmanViewIsPrivateAndAnswersWhenThereIsNone(t *testing.T) {
	store := &fixtureStore{}
	viewer := app.Member{ServerID: "200", UserID: "400"}
	friend := app.Member{ServerID: "200", UserID: "500"}
	seedSnowman(t, store, friend, core.GiftRecord{Inventory: core.Inventory{Snowballs: 5}})
	store.GrantSnowmanItems(friend, core.SnowmanItem{Part: core.SnowmanHat, Option: "antlers"})
	b := bot{guildID: viewer.ServerID, service: app.NewService(store, time.Now, func(int) int { return 0 }).WithTuning(priceFive())}
	service := b.service
	if _, err := service.BuildSnowman(t.Context(), friend, core.DefaultSnowman().With(core.SnowmanHat, "antlers")); err != nil {
		t.Fatal(err)
	}
	resolved := &discordgo.ApplicationCommandInteractionDataResolved{
		Users:   map[string]*discordgo.User{"500": {ID: "500", Username: "friend"}},
		Members: map[string]*discordgo.Member{"500": {Nick: "Friend"}},
	}
	view := func(options ...*discordgo.ApplicationCommandInteractionDataOption) []snowmanRequest {
		data := snowmanCommandData("view", options...).(discordgo.ApplicationCommandInteractionData)
		data.Resolved = resolved
		return runSnowman(t, b, snowmanInteraction(viewer, discordgo.InteractionApplicationCommand, data), func() {})
	}

	requests := view()
	if len(requests) != 2 || !strings.Contains(requests[0].body, "64") || !strings.Contains(requests[1].body, "You have no snowman yet.") {
		t.Fatalf("own, none = %+v", requests)
	}
	requests = view(&discordgo.ApplicationCommandInteractionDataOption{Type: discordgo.ApplicationCommandOptionUser, Name: "player", Value: "500"})
	if len(requests) != 2 || !strings.Contains(requests[1].body, "Friend's snowman") || !strings.Contains(requests[1].body, "Antlers") {
		t.Fatalf("friend's = %+v", requests)
	}
	requests = view(&discordgo.ApplicationCommandInteractionDataOption{Type: discordgo.ApplicationCommandOptionUser, Name: "player", Value: "999"})
	if len(requests) != 2 || !strings.Contains(requests[1].body, "Choose another player in this server.") {
		t.Fatalf("unknown player = %+v", requests)
	}
}

func TestSnowmanBuilderMarksItemsNotFoundYet(t *testing.T) {
	store := &fixtureStore{}
	member := app.Member{ServerID: "200", UserID: "400"}
	seedSnowman(t, store, member, core.GiftRecord{Inventory: core.Inventory{Snowballs: 7}})
	store.GrantSnowmanItems(member, core.SnowmanItem{Part: core.SnowmanHat, Option: "santa"})
	b := bot{guildID: member.ServerID, service: app.NewService(store, time.Now, func(int) int { return 0 }).WithTuning(priceFive())}
	requests := runSnowman(t, b, snowmanInteraction(member, discordgo.InteractionMessageComponent,
		discordgo.MessageComponentInteractionData{CustomID: snowmanIntroYesID, ComponentType: discordgo.ButtonComponent}), func() {})
	if len(requests) != 2 {
		t.Fatalf("requests = %+v", requests)
	}
	// Santa hat was found; Antlers, Devil horns, Scout hat, Fairy antlers, Bunny ears, Hijab and the Cow, Goat and Hen hats were not; the starters never are.
	const marked = "Not found yet: it drops from opened gifts"
	if got := strings.Count(requests[1].body, marked); got != 31 {
		t.Errorf("%d options marked as not found on the face page, want 31 (hat 9, eyes 8, nose 7, mouth 7)", got)
	}
	requests = runSnowman(t, b, snowmanInteraction(member, discordgo.InteractionMessageComponent,
		discordgo.MessageComponentInteractionData{CustomID: "snowman:page:body:0000000", ComponentType: discordgo.ButtonComponent}), func() {})
	if got := strings.Count(requests[1].body, marked); len(requests) != 2 || got != 16 {
		t.Errorf("%d options marked as not found on the body page, want 16 (arms 4, chest 7, feet 5)", got)
	}
}

// priceFive is the default tuning with the build price these tests were written for.
func priceFive() core.Tuning {
	tuning := core.DefaultTuning()
	tuning.SnowmanPrice = 5
	return tuning
}

func TestDraftCodeHoldsPositionsAboveNine(t *testing.T) {
	// The code is one character per part: 0-9 as before, then letters. 36 characters cover every position.
	for position := 0; position < len(draftDigits); position++ {
		if got := strings.IndexByte(draftDigits, draftDigits[position]); got != position {
			t.Fatalf("character %d decodes to %d", position, got)
		}
	}
	draft := core.DefaultSnowman().With(core.SnowmanHat, "hijab")
	code := encodeDraft(draft)
	if back, ok := decodeDraft(code); !ok || back != draft {
		t.Errorf("draft %q decodes to %+v, %v; want %+v", code, back, ok, draft)
	}
	if _, ok := decodeDraft("0000000"[:6]); ok {
		t.Error("a code with too few characters is out of date")
	}
	if _, ok := decodeDraft("zzzzzzz"); ok {
		t.Error("a position past the end of a list is out of date")
	}
}
