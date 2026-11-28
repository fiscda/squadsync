package bot_test

import (
	"context"
	"strings"
	"testing"

	"github.com/bwmarrin/discordgo"

	"squadsync-be/internal/app"
	"squadsync-be/internal/domain"
	"squadsync-be/internal/gateway"
)

const zeneTrack = "4uLU6hMCjMI75M1A2tKUQC"

// zene builds a /zene interaction; esemenyID "" leaves the option out.
func zene(discordID, link, esemenyID string, typ discordgo.InteractionType) *discordgo.Interaction {
	options := []*discordgo.ApplicationCommandInteractionDataOption{{
		Name: "link", Type: discordgo.ApplicationCommandOptionString, Value: link,
	}}
	if esemenyID != "" || typ == discordgo.InteractionApplicationCommandAutocomplete {
		options = append(options, &discordgo.ApplicationCommandInteractionDataOption{
			Name: "esemeny", Type: discordgo.ApplicationCommandOptionString, Value: esemenyID,
			Focused: typ == discordgo.InteractionApplicationCommandAutocomplete,
		})
	}
	return &discordgo.Interaction{
		Type:      typ,
		GuildID:   "guild-1",
		ChannelID: "chan-1",
		Member:    &discordgo.Member{User: &discordgo.User{ID: discordID}},
		Data:      discordgo.ApplicationCommandInteractionData{Name: "zene", Options: options},
	}
}

// partyWithZene proposes and confirms an Esemeny of the world with Bela as
// the only Resztvevo, with Lejatszasi lista on.
func (w world) partyWithZene(t *testing.T, title string) domain.Esemeny {
	t.Helper()
	ctx := context.Background()
	a := w.h.App
	e, err := a.ProposeEsemeny(ctx, "anna", w.csoport.ID, app.EsemenyInput{
		Title:     title,
		Idopontok: []app.IdopontInput{{Start: "2026-12-05T20:00"}},
	})
	if err != nil {
		t.Fatalf("ProposeEsemeny: %v", err)
	}
	d, _ := a.Esemeny(ctx, "anna", e.ID)
	if err := a.SetVisszajelzes(ctx, "bela", e.ID, d.Idopontok[0].ID, domain.Igen); err != nil {
		t.Fatalf("SetVisszajelzes: %v", err)
	}
	if err := a.ConfirmIdopont(ctx, "anna", e.ID, d.Idopontok[0].ID); err != nil {
		t.Fatalf("ConfirmIdopont: %v", err)
	}
	if err := a.SetKiegeszito(ctx, "anna", e.ID, domain.LejatszasiLista, true); err != nil {
		t.Fatalf("SetKiegeszito: %v", err)
	}
	return e
}

// completeZene routes a /zene and returns the deferred reply's text.
func (w world) completeZene(t *testing.T, i *discordgo.Interaction) string {
	t.Helper()
	ctx := context.Background()
	routed := w.router.Route(ctx, i)
	if routed.Response.Type != discordgo.InteractionResponseDeferredChannelMessageWithSource ||
		routed.Response.Data.Flags&discordgo.MessageFlagsEphemeral == 0 || routed.Complete == nil {
		t.Fatalf("reply = %+v, want an ephemeral deferred reply", routed.Response)
	}
	edit := routed.Complete(ctx)
	if edit == nil || edit.Content == nil {
		t.Fatalf("completion = %+v", edit)
	}
	return *edit.Content
}

func TestZeneAddsADalToTheCallersEsemeny(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	e := w.partyWithZene(t, "Szilveszter")
	w.h.Spotify.SetTrack(gateway.SpotifyTrack{ID: zeneTrack, Name: "Never Gonna Give You Up", Artists: []string{"Rick Astley"}})
	link := "https://open.spotify.com/track/" + zeneTrack + "?si=abc"

	// Autocomplete offers Bela's one Esemeny, and nothing to Anna, who isn't
	// a Resztvevo.
	resp := w.router.Route(ctx, zene("d-bela", "", "", discordgo.InteractionApplicationCommandAutocomplete)).Response
	if len(resp.Data.Choices) != 1 || resp.Data.Choices[0].Value != e.ID || !strings.Contains(resp.Data.Choices[0].Name, "Szilveszter (Péntek esték)") {
		t.Fatalf("Bela's choices = %+v", resp.Data.Choices)
	}
	resp = w.router.Route(ctx, zene("d-anna", "", "", discordgo.InteractionApplicationCommandAutocomplete)).Response
	if len(resp.Data.Choices) != 0 {
		t.Fatalf("Anna's choices = %+v, want none", resp.Data.Choices)
	}

	// With one Esemeny the option may be left out.
	if got := w.completeZene(t, zene("d-bela", link, "", discordgo.InteractionApplicationCommand)); got != "Hozzáadva: **Never Gonna Give You Up** – Rick Astley" {
		t.Fatalf("reply = %q", got)
	}
	l, err := w.h.App.LejatszasiLista(ctx, "bela", e.ID)
	if err != nil || len(l.Dalok) != 1 || l.Dalok[0].TrackID != zeneTrack || l.Dalok[0].AddedBy != "bela" {
		t.Fatalf("lista = %+v, %v", l, err)
	}

	// Errors come back as ephemeral text.
	if got := w.completeZene(t, zene("d-bela", "spotify:track:"+zeneTrack, e.ID, discordgo.InteractionApplicationCommand)); !strings.Contains(got, "már rajta van") {
		t.Fatalf("duplicate reply = %q", got)
	}
	if got := w.completeZene(t, zene("d-anna", link, e.ID, discordgo.InteractionApplicationCommand)); !strings.Contains(got, "résztvevők") {
		t.Fatalf("non-Resztvevo reply = %q", got)
	}
	expectEphemeral(t, w.router.Route(ctx, zene("d-bela", "https://example.com/x", e.ID, discordgo.InteractionApplicationCommand)).Response, "Ez nem Spotify dal link")
	expectEphemeral(t, w.router.Route(ctx, zene("d-anna", link, "", discordgo.InteractionApplicationCommand)).Response, "Nincs olyan eseményed")

	// With two Esemenyek, the caller must choose.
	w.partyWithZene(t, "Buli")
	expectEphemeral(t, w.router.Route(ctx, zene("d-bela", link, "", discordgo.InteractionApplicationCommand)).Response, "válaszd ki")
}
