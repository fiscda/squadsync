package app_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"squadsync-be/internal/app"
	"squadsync-be/internal/apptest"
	"squadsync-be/internal/domain"
	"squadsync-be/internal/gateway"
)

// ertesitesDMs returns the Kiegeszito notifications sent by DM, by
// recipient Discord id.
func ertesitesDMs(h *apptest.Harness) map[string][]gateway.KiegeszitoErtesites {
	out := map[string][]gateway.KiegeszitoErtesites{}
	for _, dm := range h.Discord.DMs() {
		if dm.KiegeszitoErtesites != nil {
			out[dm.DiscordID] = append(out[dm.DiscordID], *dm.KiegeszitoErtesites)
		}
	}
	return out
}

func recipients(m map[string][]gateway.KiegeszitoErtesites) []string {
	var out []string
	for id := range m {
		out = append(out, id)
	}
	slices.Sort(out)
	return out
}

// ertesitesTrip has Anna propose an Esemeny to Bela, Cecil and Dora, switch
// on the given Kiegeszitok, and have Anna, Bela and Cecil say igen to its
// first Idopont (Dora says nem). It isn't confirmed yet.
func ertesitesTrip(t *testing.T, kinds ...domain.KiegeszitoKind) (*apptest.Harness, app.EsemenyDetail) {
	t.Helper()
	h := apptest.New(t)
	c := csoportOf(t, h, "bela", "cecil", "dora")
	e := propose(t, h, "anna", c.ID, 2)
	for _, k := range kinds {
		switchKiegeszito(t, h, "anna", e.ID, k, true)
	}
	d := detail(t, h, "anna", e.ID)
	for _, who := range []string{"anna", "bela", "cecil"} {
		answer(t, h, who, d, 0, domain.Igen)
	}
	answer(t, h, "dora", d, 0, domain.Nem)
	return h, d
}

func setAutoigeny(t *testing.T, h *apptest.Harness, esemenyID string, darab int) {
	t.Helper()
	if err := h.App.SetAutoigeny(context.Background(), "anna", esemenyID, darab); err != nil {
		t.Fatalf("SetAutoigeny(%d): %v", darab, err)
	}
}

func TestConfirmingSendsWhatTheKiegeszitokNeedDecidedToTheResztvevok(t *testing.T) {
	h, d := ertesitesTrip(t, domain.Autok, domain.Felszereles, domain.Kaja)
	ctx := context.Background()
	setAutoigeny(t, h, d.ID, 2)
	if _, err := h.App.AddTetel(ctx, "anna", d.ID, app.TetelInput{Name: "Sátor", Quantity: 3}); err != nil {
		t.Fatalf("AddTetel: %v", err)
	}
	if _, err := h.App.AddEtkezes(ctx, "anna", d.ID, "Szombat vacsora"); err != nil {
		t.Fatalf("AddEtkezes: %v", err)
	}
	if got := ertesitesDMs(h); len(got) != 0 {
		t.Fatalf("notifications before confirming = %v, want none", got)
	}

	confirm(t, h, "anna", d, 0)

	got := ertesitesDMs(h)
	// Only Resztvevok, and not the Szervezo who confirmed.
	if r := recipients(got); !slices.Equal(r, []string{"discord-bela", "discord-cecil"}) {
		t.Fatalf("recipients = %v", r)
	}
	n := got["discord-bela"][0]
	if n.Headline != "📋 Döntésre vár" || n.Title != "Társasjáték" || !n.AutoValasz || n.Link != esemenyURL(d.ID) || n.EsemenyID != d.ID {
		t.Fatalf("notification = %+v", n)
	}
	want := []string{
		"🚗 Autók: 2 kell, eddig 0 vállalta. Tudsz autót hozni?",
		"🎒 Felszerelés: 3 db hiányzik még – vállald, amit hozol",
		"🍽 Kaja: javasolj és szavazz – Szombat vacsora",
	}
	if !slices.Equal(n.Lines, want) {
		t.Fatalf("lines = %q, want %q", n.Lines, want)
	}
}

func TestConfirmingWithNothingToDecideSendsNoNotification(t *testing.T) {
	h, d := ertesitesTrip(t, domain.Autok, domain.Felszereles, domain.Kaja)
	confirm(t, h, "anna", d, 0)
	if got := ertesitesDMs(h); len(got) != 0 {
		t.Fatalf("notifications = %v, want none", got)
	}
}

func TestWithACsatornaTheNotificationIsPostedThere(t *testing.T) {
	h, d := ertesitesTrip(t, domain.Autok)
	linkCsatorna(t, h, d.CsoportID)
	setAutoigeny(t, h, d.ID, 1)
	confirm(t, h, "anna", d, 0)

	posts := h.Discord.Ertesitesek()
	if len(posts) != 1 || posts[0].ChannelID != "chan-1" || !posts[0].Ertesites.AutoValasz {
		t.Fatalf("posts = %+v", posts)
	}
	if got := ertesitesDMs(h); len(got) != 0 {
		t.Fatalf("DMs = %v, want none: the Tags see the Csatorna", got)
	}
}

func TestResztvevokAnswerTheAutoigeny(t *testing.T) {
	h, d := ertesitesTrip(t, domain.Autok)
	ctx := context.Background()
	setAutoigeny(t, h, d.ID, 2)

	// Answering needs a confirmed Esemeny.
	if err := h.App.SetAutovalasz(ctx, "bela", d.ID, true); !errors.Is(err, app.ErrClaimingClosed) {
		t.Fatalf("SetAutovalasz before confirming: %v, want ErrClaimingClosed", err)
	}
	confirm(t, h, "anna", d, 0)
	if err := h.App.SetAutovalasz(ctx, "bela", d.ID, true); err != nil {
		t.Fatalf("SetAutovalasz(bela): %v", err)
	}
	if err := h.App.SetAutovalasz(ctx, "cecil", d.ID, false); err != nil {
		t.Fatalf("SetAutovalasz(cecil): %v", err)
	}
	// Dora said nem to the Idopont: she isn't a Resztvevo.
	if err := h.App.SetAutovalasz(ctx, "dora", d.ID, true); !errors.Is(err, app.ErrNotResztvevo) {
		t.Fatalf("SetAutovalasz(dora): %v, want ErrNotResztvevo", err)
	}
	// A Sofor counts as a pledge without answering.
	autoOffer(t, h, "anna", d.ID, 3)

	a := autokOf(t, h, "bela", d.ID)
	if a.Autoigeny != 2 || a.Vallalok != 2 || a.SajatAutovalasz == nil || !*a.SajatAutovalasz || a.CanSetAutoigeny {
		t.Fatalf("autok for bela = %+v", a)
	}
	if len(a.Autovalaszok) != 2 || a.Autovalaszok[0].Name != "bela" || !a.Autovalaszok[0].Hoz || a.Autovalaszok[1].Name != "cecil" || a.Autovalaszok[1].Hoz {
		t.Fatalf("autovalaszok = %+v", a.Autovalaszok)
	}
	if !autokOf(t, h, "anna", d.ID).CanSetAutoigeny {
		t.Fatal("the Szervezo can't set the Autoigeny")
	}
	if sum := lastSummary(t, h); !strings.Contains(sum, "🚗 2/2 autó") {
		t.Fatalf("summary = %q", sum)
	}

	// Bela drops out: his pledge goes with him.
	answer(t, h, "bela", d, 0, domain.Nem)
	if a := autokOf(t, h, "anna", d.ID); a.Vallalok != 1 || len(a.Autovalaszok) != 1 {
		t.Fatalf("after bela dropped out: %+v", a)
	}
}

// lastSummary is the Kiegeszito summary of the last Esemeny message sent.
func lastSummary(t *testing.T, h *apptest.Harness) string {
	t.Helper()
	edits := h.Discord.Edits()
	if len(edits) > 0 {
		return edits[len(edits)-1].Message.KiegeszitoSummary
	}
	t.Fatal("no esemeny message edited")
	return ""
}

func TestOnlyTheSzervezoSetsTheAutoigeny(t *testing.T) {
	h, d := ertesitesTrip(t, domain.Autok)
	ctx := context.Background()
	if err := h.App.SetAutoigeny(ctx, "bela", d.ID, 2); !errors.Is(err, app.ErrNotPermitted) {
		t.Fatalf("SetAutoigeny(bela): %v, want ErrNotPermitted", err)
	}
	if err := h.App.SetAutoigeny(ctx, "anna", d.ID, app.MaxAutoigeny+1); !errors.Is(err, app.ErrInvalidInput) {
		t.Fatalf("SetAutoigeny(too many): %v, want ErrInvalidInput", err)
	}
}

func TestRaisingTheAutoigenyOnAConfirmedEsemenyAsksForAutok(t *testing.T) {
	h, d := ertesitesTrip(t, domain.Autok)
	confirm(t, h, "anna", d, 0)
	setAutoigeny(t, h, d.ID, 1)

	got := ertesitesDMs(h)
	if r := recipients(got); !slices.Equal(r, []string{"discord-bela", "discord-cecil"}) {
		t.Fatalf("recipients = %v", r)
	}
	if n := got["discord-cecil"][0]; n.Headline != "🚗 Autók kellenek" || !n.AutoValasz {
		t.Fatalf("notification = %+v", n)
	}

	// Setting the same number again, or a lower one, asks nobody.
	setAutoigeny(t, h, d.ID, 3)
	setAutoigeny(t, h, d.ID, 3)
	setAutoigeny(t, h, d.ID, 2)
	setAutoigeny(t, h, d.ID, 0)
	if n := len(ertesitesDMs(h)["discord-cecil"]); n != 2 {
		t.Fatalf("cecil got %d notifications, want 2 (for 1, then 3)", n)
	}
	// Enough pledged: raising the need asks nobody either.
	ctx := context.Background()
	for _, who := range []string{"bela", "cecil"} {
		if err := h.App.SetAutovalasz(ctx, who, d.ID, true); err != nil {
			t.Fatalf("SetAutovalasz(%s): %v", who, err)
		}
	}
	setAutoigeny(t, h, d.ID, 2)
	if n := len(ertesitesDMs(h)["discord-cecil"]); n != 2 {
		t.Fatalf("cecil got %d notifications, want still 2", n)
	}
}

func TestANewEtkezesOnAConfirmedEsemenyAnnouncesItsSzavazas(t *testing.T) {
	h, d := ertesitesTrip(t, domain.Kaja)
	confirm(t, h, "anna", d, 0)
	if _, err := h.App.AddEtkezes(context.Background(), "anna", d.ID, "Vasárnap ebéd"); err != nil {
		t.Fatalf("AddEtkezes: %v", err)
	}
	got := ertesitesDMs(h)
	if r := recipients(got); !slices.Equal(r, []string{"discord-bela", "discord-cecil"}) {
		t.Fatalf("recipients = %v", r)
	}
	n := got["discord-bela"][0]
	if n.Headline != "🍽 Új szavazás a kajáról" || n.AutoValasz || len(n.Lines) != 1 || !strings.HasPrefix(n.Lines[0], "Vasárnap ebéd:") {
		t.Fatalf("notification = %+v", n)
	}
}

func TestNewTetelekAreBatchedIntoOneNotification(t *testing.T) {
	h, d := ertesitesTrip(t, domain.Felszereles)
	ctx := context.Background()
	confirm(t, h, "anna", d, 0)

	add := func(who, name string, quantity int) {
		t.Helper()
		if _, err := h.App.AddTetel(ctx, who, d.ID, app.TetelInput{Name: name, Quantity: quantity}); err != nil {
			t.Fatalf("AddTetel(%s): %v", name, err)
		}
	}
	runJobs := func() {
		t.Helper()
		if err := h.App.RunDueJobs(ctx); err != nil {
			t.Fatalf("RunDueJobs: %v", err)
		}
	}
	add("anna", "Sátor", 2)
	h.Clock.Advance(3 * time.Minute)
	add("anna", "Gázpalack", 1)
	runJobs()
	if got := ertesitesDMs(h); len(got) != 0 {
		t.Fatalf("notifications before the batch ends = %v", got)
	}

	h.Clock.Advance(8 * time.Minute)
	runJobs()
	got := ertesitesDMs(h)
	// Anna added them all, so she isn't told.
	if r := recipients(got); !slices.Equal(r, []string{"discord-bela", "discord-cecil"}) {
		t.Fatalf("recipients = %v", r)
	}
	n := got["discord-bela"][0]
	want := []string{"Sátor: még 2 db kell", "Gázpalack: még 1 db kell"}
	if n.Headline != "🎒 Új tételek a felszereléslistán" || !slices.Equal(n.Lines, want) {
		t.Fatalf("notification = %+v, want lines %q", n, want)
	}

	// A Tetel added later starts a new batch with only itself.
	add("bela", "Bogrács", 1)
	h.Clock.Advance(11 * time.Minute)
	runJobs()
	got = ertesitesDMs(h)
	if len(got["discord-bela"]) != 1 || len(got["discord-cecil"]) != 2 || len(got["discord-anna"]) != 1 {
		t.Fatalf("after the second batch: %v", got)
	}
	if lines := got["discord-anna"][0].Lines; !slices.Equal(lines, []string{"Bogrács: még 1 db kell"}) {
		t.Fatalf("second batch lines = %q", lines)
	}
}

func TestATetelBatchIsDroppedWhenTheEsemenyIsReopened(t *testing.T) {
	h, d := ertesitesTrip(t, domain.Felszereles)
	ctx := context.Background()
	confirm(t, h, "anna", d, 0)
	if _, err := h.App.AddTetel(ctx, "anna", d.ID, app.TetelInput{Name: "Sátor", Quantity: 1}); err != nil {
		t.Fatalf("AddTetel: %v", err)
	}
	reopen(t, h, "anna", d.ID)
	h.Clock.Advance(15 * time.Minute)
	if err := h.App.RunDueJobs(ctx); err != nil {
		t.Fatalf("RunDueJobs: %v", err)
	}
	if got := ertesitesDMs(h); len(got) != 0 {
		t.Fatalf("notifications = %v, want none", got)
	}
}
