package bot

import (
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
