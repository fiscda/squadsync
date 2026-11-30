package bot_test

import (
	"context"
	"testing"

	"github.com/bwmarrin/discordgo"

	"squadsync-be/internal/app"
	"squadsync-be/internal/bot"
	"squadsync-be/internal/domain"
)

// autovalaszButton is a press of an Autoigeny answer button.
func autovalaszButton(t *testing.T, discordID, esemenyID, valasz string) *discordgo.Interaction {
	t.Helper()
	id, err := bot.CustomID("av", esemenyID, valasz)
	if err != nil {
		t.Fatalf("CustomID: %v", err)
	}
	return &discordgo.Interaction{
		Type: discordgo.InteractionMessageComponent,
		User: &discordgo.User{ID: discordID},
		Data: discordgo.MessageComponentInteractionData{CustomID: id, ComponentType: discordgo.ButtonComponent},
	}
}

func TestAutovalaszButtonsRecordWhetherTheResztvevoBringsAnAuto(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	a := w.h.App
	e, err := a.ProposeEsemeny(ctx, "anna", w.csoport.ID, app.EsemenyInput{
		Title:     "Balaton",
		Idopontok: []app.IdopontInput{{Start: "2026-12-05T20:00"}},
	})
	if err != nil {
		t.Fatalf("ProposeEsemeny: %v", err)
	}
	if err := a.SetKiegeszito(ctx, "anna", e.ID, domain.Autok, true); err != nil {
		t.Fatalf("SetKiegeszito: %v", err)
	}
	d, _ := a.Esemeny(ctx, "anna", e.ID)
	if err := a.SetVisszajelzes(ctx, "anna", e.ID, d.Idopontok[0].ID, domain.Igen); err != nil {
		t.Fatalf("SetVisszajelzes: %v", err)
	}

	// Not confirmed yet.
	expectEphemeral(t, w.router.Route(ctx, autovalaszButton(t, "d-bela", e.ID, "igen")).Response, "nincs véglegesítve")
	if err := a.ConfirmIdopont(ctx, "anna", e.ID, d.Idopontok[0].ID); err != nil {
		t.Fatalf("ConfirmIdopont: %v", err)
	}
	// Bela never said igen: he isn't a Resztvevo.
	expectEphemeral(t, w.router.Route(ctx, autovalaszButton(t, "d-bela", e.ID, "igen")).Response, "Csak a résztvevők")
	expectEphemeral(t, w.router.Route(ctx, autovalaszButton(t, "d-anna", e.ID, "igen")).Response, "hozol autót")
	expectEphemeral(t, w.router.Route(ctx, autovalaszButton(t, "d-anna", e.ID, "talan")).Response, "")

	autok, err := a.Autok(ctx, "anna", e.ID)
	if err != nil {
		t.Fatalf("Autok: %v", err)
	}
	if autok.SajatAutovalasz == nil || !*autok.SajatAutovalasz {
		t.Fatalf("anna's answer = %v, want igen", autok.SajatAutovalasz)
	}
	expectEphemeral(t, w.router.Route(ctx, autovalaszButton(t, "d-anna", e.ID, "nem")).Response, "nem tudsz")
	if autok, _ := a.Autok(ctx, "anna", e.ID); autok.SajatAutovalasz == nil || *autok.SajatAutovalasz {
		t.Fatalf("anna's answer = %v, want nem", autok.SajatAutovalasz)
	}
}
