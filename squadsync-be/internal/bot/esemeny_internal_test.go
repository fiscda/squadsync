package bot

import (
	"strings"
	"testing"

	"squadsync-be/internal/gateway"
)

func TestAnIdopontLineCountsVendegekOnTopOfTheTags(t *testing.T) {
	got := allas(gateway.IdopontLine{Igen: 3, VendegIgen: 1, Talan: 1, Helyezes: 1})
	want := "✅ 3 (+1 vendég) igen · 🤔 1 talán · ❌ 0 nem · 🏆 1. hely"
	if got != want {
		t.Fatalf("allas = %q, want %q", got, want)
	}
	// Only Vendegek answered: the counts show, with no Helyezes.
	got = allas(gateway.IdopontLine{VendegNem: 2})
	if want := "✅ 0 igen · 🤔 0 talán · ❌ 0 (+2 vendég) nem"; got != want {
		t.Fatalf("allas = %q, want %q", got, want)
	}
}

func TestTheWebPageIsAClickableLinkInTheDescription(t *testing.T) {
	render := func(m gateway.EsemenyMessage) string {
		t.Helper()
		embeds, _, err := renderEsemeny(m)
		if err != nil {
			t.Fatalf("renderEsemeny: %v", err)
		}
		if embeds[0].Footer != nil {
			t.Fatalf("footer = %q: a footer is never clickable", embeds[0].Footer.Text)
		}
		return embeds[0].Description
	}
	public := "https://squadsync.example/esemenyek/e1"
	if got := render(gateway.EsemenyMessage{Description: "Hozz kockát", URL: public, PageURL: public}); got != "Hozz kockát\n\n🌐 [Weboldal]("+public+")" {
		t.Fatalf("description = %q", got)
	}
	local := "http://localhost:3000/esemenyek/e1"
	if got := render(gateway.EsemenyMessage{PageURL: local}); got != "🌐 Weboldal: "+local {
		t.Fatalf("description = %q", got)
	}
	// A long description is cut so the link still fits.
	long := strings.Repeat("a", maxEmbedDescriptionLength)
	got := render(gateway.EsemenyMessage{Description: long, PageURL: local})
	if len([]rune(got)) > maxEmbedDescriptionLength || !strings.HasSuffix(got, local) {
		t.Fatalf("long description: %d runes, suffix %q", len([]rune(got)), got[len(got)-40:])
	}
}

func TestAKiegeszitoNotificationEscapesItsLinesAndCanAskForAutok(t *testing.T) {
	n := gateway.KiegeszitoErtesites{
		EsemenyID: "e1", Headline: "📋 Döntésre vár", CsoportName: "Péntek esték", Title: "Balaton_túra",
		Lines: []string{"🍽 Kaja: javasolj és szavazz – *pizza*"}, AutoValasz: true, Link: "http://localhost:3000/esemenyek/e1",
	}
	msg, err := renderErtesites(n, true)
	if err != nil {
		t.Fatalf("renderErtesites: %v", err)
	}
	want := "📋 Döntésre vár: **Balaton\\_túra** (Péntek esték)\n• 🍽 Kaja: javasolj és szavazz – \\*pizza\\*\nhttp://localhost:3000/esemenyek/e1"
	if msg.Content != want {
		t.Fatalf("content = %q, want %q", msg.Content, want)
	}
	if len(msg.Components) != 1 {
		t.Fatalf("components = %+v", msg.Components)
	}
	n.AutoValasz = false
	if msg, _ := renderErtesites(n, false); len(msg.Components) != 0 || strings.Contains(msg.Content, "Péntek") {
		t.Fatalf("without buttons, in a channel: %+v", msg)
	}
}
