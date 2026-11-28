package app_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"squadsync-be/internal/app"
	"squadsync-be/internal/apptest"
	"squadsync-be/internal/domain"
)

// kajaWorld is vendegWorld with Kaja switched on, confirmed: Anna (the
// Szervezo), Bela, Vera (a Felhasznalo Vendeg) and Nagyi (Bela's name-only
// Vendeg) are Resztvevok, Cecil said nem.
func kajaWorld(t *testing.T) vendegWorld {
	t.Helper()
	w := newVendegWorld(t)
	switchKiegeszito(t, w.h, "anna", w.d.ID, domain.Kaja, true)
	return w.confirmed(t)
}

func kajaOf(t *testing.T, w vendegWorld, felhasznaloID string) app.Kaja {
	t.Helper()
	k, err := w.h.App.Kaja(context.Background(), felhasznaloID, w.d.ID)
	if err != nil {
		t.Fatalf("Kaja(%s): %v", felhasznaloID, err)
	}
	return k
}

func kajaEtkezes(t *testing.T, k app.Kaja, id string) app.EtkezesAllas {
	t.Helper()
	for _, et := range k.Etkezesek {
		if et.ID == id {
			return et
		}
	}
	t.Fatalf("etkezes %s not in %+v", id, k.Etkezesek)
	return app.EtkezesAllas{}
}

func kajaAddEtkezes(t *testing.T, w vendegWorld, name string) domain.Etkezes {
	t.Helper()
	et, err := w.h.App.AddEtkezes(context.Background(), "anna", w.d.ID, name)
	if err != nil {
		t.Fatalf("AddEtkezes(%s): %v", name, err)
	}
	return et
}

func kajaAddJavaslat(t *testing.T, w vendegWorld, who, etkezesID, name string) domain.Javaslat {
	t.Helper()
	j, err := w.h.App.AddJavaslat(context.Background(), who, w.d.ID, etkezesID, app.JavaslatInput{Name: name})
	if err != nil {
		t.Fatalf("AddJavaslat(%s, %s): %v", who, name, err)
	}
	return j
}

func kajaBack(t *testing.T, w vendegWorld, who, javaslatID string, backed bool) {
	t.Helper()
	if err := w.h.App.SetSzavazat(context.Background(), who, w.d.ID, javaslatID, app.SzavazatInput{Backed: backed}); err != nil {
		t.Fatalf("SetSzavazat(%s, %v): %v", who, backed, err)
	}
}

// kajaShown lists an Etkezes's Javaslatok as "name:helyezes(backer,backer)"
// in the order they are shown.
func kajaShown(et app.EtkezesAllas) string {
	var out []string
	for _, j := range et.Javaslatok {
		var names []string
		for _, s := range j.Tamogatok {
			names = append(names, s.Name)
		}
		out = append(out, fmt.Sprintf("%s:%d(%s)", j.Name, j.Helyezes, strings.Join(names, ",")))
	}
	return strings.Join(out, " ")
}

func TestOnlyTheSzervezoSetsUpEtkezesekInEgyeztetesAndVeglegesitve(t *testing.T) {
	w := newVendegWorld(t) // still in Egyeztetes
	ctx := context.Background()
	h := w.h

	_, err := h.App.AddEtkezes(ctx, "anna", w.d.ID, "Szombat vacsora")
	expectErr(t, "AddEtkezes while Kaja is off", err, app.ErrKiegeszitoOff)
	switchKiegeszito(t, h, "anna", w.d.ID, domain.Kaja, true)

	// Setup is open in Egyeztetes, but only to the Szervezo.
	vacsora := kajaAddEtkezes(t, w, "  Szombat vacsora ")
	if vacsora.Name != "Szombat vacsora" {
		t.Fatalf("name = %q, want it trimmed", vacsora.Name)
	}
	for _, who := range []string{"bela", "cecil", "vera"} {
		_, err := h.App.AddEtkezes(ctx, who, w.d.ID, "Reggeli")
		expectErr(t, who+" adding an Etkezes", err, app.ErrNotPermitted)
		expectErr(t, who+" renaming", h.App.RenameEtkezes(ctx, who, w.d.ID, vacsora.ID, "Más"), app.ErrNotPermitted)
		expectErr(t, who+" moving", h.App.MoveEtkezes(ctx, who, w.d.ID, vacsora.ID, 1), app.ErrNotPermitted)
		expectErr(t, who+" deleting", h.App.DeleteEtkezes(ctx, who, w.d.ID, vacsora.ID), app.ErrNotPermitted)
	}
	if _, err := h.App.AddEtkezes(ctx, "dani", w.d.ID, "Reggeli"); err == nil {
		t.Fatalf("an outsider adding an Etkezes succeeded")
	} else {
		expectErr(t, "an outsider adding", err, app.ErrNotFound)
	}
	for _, bad := range []string{"", "   ", strings.Repeat("x", app.MaxEtkezesNameLength+1)} {
		_, err := h.App.AddEtkezes(ctx, "anna", w.d.ID, bad)
		expectErr(t, fmt.Sprintf("AddEtkezes(%q)", bad), err, app.ErrInvalidInput)
	}

	// Rename and reorder, also once Veglegesitve.
	reggeli := kajaAddEtkezes(t, w, "Reggeli")
	ebed := kajaAddEtkezes(t, w, "Ebéd")
	order := func() string {
		var names []string
		for _, et := range kajaOf(t, w, "bela").Etkezesek {
			names = append(names, et.Name)
		}
		return strings.Join(names, ",")
	}
	if got := order(); got != "Szombat vacsora,Reggeli,Ebéd" {
		t.Fatalf("order = %s", got)
	}
	if err := h.App.MoveEtkezes(ctx, "anna", w.d.ID, ebed.ID, -1); err != nil {
		t.Fatalf("MoveEtkezes up: %v", err)
	}
	if err := h.App.MoveEtkezes(ctx, "anna", w.d.ID, vacsora.ID, -1); err != nil { // already first
		t.Fatalf("MoveEtkezes past the start: %v", err)
	}
	if err := h.App.MoveEtkezes(ctx, "anna", w.d.ID, vacsora.ID, 1); err != nil {
		t.Fatalf("MoveEtkezes down: %v", err)
	}
	if got := order(); got != "Ebéd,Szombat vacsora,Reggeli" {
		t.Fatalf("order after moving = %s", got)
	}
	expectErr(t, "a direction of 2", h.App.MoveEtkezes(ctx, "anna", w.d.ID, vacsora.ID, 2), app.ErrInvalidInput)
	expectErr(t, "an empty new name", h.App.RenameEtkezes(ctx, "anna", w.d.ID, vacsora.ID, " "), app.ErrInvalidInput)
	expectErr(t, "an unknown Etkezes", h.App.RenameEtkezes(ctx, "anna", w.d.ID, "nope", "x"), app.ErrNotFound)

	w = w.confirmed(t) // Veglegesitve
	if err := h.App.RenameEtkezes(ctx, "anna", w.d.ID, ebed.ID, "Késői ebéd"); err != nil {
		t.Fatalf("RenameEtkezes in Veglegesitve: %v", err)
	}
	if err := h.App.DeleteEtkezes(ctx, "anna", w.d.ID, reggeli.ID); err != nil {
		t.Fatalf("DeleteEtkezes in Veglegesitve: %v", err)
	}
	if got := order(); got != "Késői ebéd,Szombat vacsora" {
		t.Fatalf("order after delete = %s", got)
	}
	// A position gap is closed: moving still swaps the neighbours.
	if err := h.App.MoveEtkezes(ctx, "anna", w.d.ID, ebed.ID, 1); err != nil {
		t.Fatalf("MoveEtkezes after delete: %v", err)
	}
	if got := order(); got != "Szombat vacsora,Késői ebéd" {
		t.Fatalf("order after delete and move = %s", got)
	}
	if k := kajaOf(t, w, "anna"); !k.CanSetup {
		t.Fatalf("the Szervezo doesn't see CanSetup")
	}
	if k := kajaOf(t, w, "bela"); k.CanSetup {
		t.Fatalf("Bela sees CanSetup")
	}

	// Closed once Elmaradt.
	cancelEsemeny(t, h, "anna", w.d.ID)
	_, err = h.App.AddEtkezes(ctx, "anna", w.d.ID, "Vasárnap")
	expectErr(t, "AddEtkezes once Elmaradt", err, app.ErrSetupClosed)
	expectErr(t, "DeleteEtkezes once Elmaradt", h.App.DeleteEtkezes(ctx, "anna", w.d.ID, ebed.ID), app.ErrSetupClosed)
	if k := kajaOf(t, w, "anna"); k.CanSetup {
		t.Fatalf("the Szervezo sees CanSetup once Elmaradt")
	}
}

func TestEtkezesekHaveALimit(t *testing.T) {
	w := kajaWorld(t)
	for n := 0; n < app.MaxEtkezesek; n++ {
		kajaAddEtkezes(t, w, fmt.Sprintf("Étkezés %d", n))
	}
	_, err := w.h.App.AddEtkezes(context.Background(), "anna", w.d.ID, "Eggyel több")
	expectErr(t, "one Etkezes too many", err, app.ErrKajaLimit)
}

func TestOnlyResztvevokAddJavaslatokAndOnlyInVeglegesitve(t *testing.T) {
	w := newVendegWorld(t)
	ctx := context.Background()
	h := w.h
	switchKiegeszito(t, h, "anna", w.d.ID, domain.Kaja, true)
	vacsora := kajaAddEtkezes(t, w, "Szombat vacsora")

	_, err := h.App.AddJavaslat(ctx, "bela", w.d.ID, vacsora.ID, app.JavaslatInput{Name: "Gulyás"})
	expectErr(t, "a Javaslat in Egyeztetes", err, app.ErrClaimingClosed)
	if k := kajaOf(t, w, "bela"); k.CanClaim {
		t.Fatalf("CanClaim in Egyeztetes")
	}

	w = w.confirmed(t)
	gulyas, err := h.App.AddJavaslat(ctx, "bela", w.d.ID, vacsora.ID, app.JavaslatInput{Name: " Gulyás ", Note: " bográcsban "})
	if err != nil || gulyas.Name != "Gulyás" || gulyas.Note != "bográcsban" || gulyas.AddedBy != "bela" {
		t.Fatalf("Bela's Javaslat = %+v, %v", gulyas, err)
	}
	kajaAddJavaslat(t, w, "vera", vacsora.ID, "Pizza")  // a Felhasznalo Vendeg
	kajaAddJavaslat(t, w, "anna", vacsora.ID, "Tészta") // the Szervezo is a Resztvevo too

	_, err = h.App.AddJavaslat(ctx, "cecil", w.d.ID, vacsora.ID, app.JavaslatInput{Name: "Lángos"})
	expectErr(t, "a non-Resztvevo adding", err, app.ErrNotResztvevo)
	if k := kajaOf(t, w, "cecil"); k.CanClaim {
		t.Fatalf("a non-Resztvevo sees CanClaim")
	}
	_, err = h.App.AddJavaslat(ctx, "dani", w.d.ID, vacsora.ID, app.JavaslatInput{Name: "Lángos"})
	expectErr(t, "an outsider adding", err, app.ErrNotFound)
	_, err = h.App.AddJavaslat(ctx, "bela", w.d.ID, "nope", app.JavaslatInput{Name: "Lángos"})
	expectErr(t, "a Javaslat for an unknown Etkezes", err, app.ErrNotFound)
	for _, bad := range []app.JavaslatInput{{Name: " "}, {Name: strings.Repeat("x", app.MaxJavaslatNameLength+1)}, {Name: "x", Note: strings.Repeat("y", app.MaxJavaslatNoteLength+1)}} {
		_, err := h.App.AddJavaslat(ctx, "bela", w.d.ID, vacsora.ID, bad)
		expectErr(t, fmt.Sprintf("AddJavaslat(%q)", bad.Name), err, app.ErrInvalidInput)
	}

	// Only the adder and the Szervezo delete one.
	expectErr(t, "Vera deleting Bela's Javaslat", h.App.DeleteJavaslat(ctx, "vera", w.d.ID, gulyas.ID), app.ErrNotPermitted)
	expectErr(t, "Cecil deleting Bela's Javaslat", h.App.DeleteJavaslat(ctx, "cecil", w.d.ID, gulyas.ID), app.ErrNotPermitted)
	k := kajaOf(t, w, "bela")
	for _, j := range kajaEtkezes(t, k, vacsora.ID).Javaslatok {
		if want := j.AddedBy == "bela"; j.CanDelete != want {
			t.Fatalf("Bela's CanDelete on %s = %v, want %v", j.Name, j.CanDelete, want)
		}
	}
	for _, j := range kajaEtkezes(t, kajaOf(t, w, "anna"), vacsora.ID).Javaslatok {
		if !j.CanDelete {
			t.Fatalf("the Szervezo can't delete %s", j.Name)
		}
	}
	if err := h.App.DeleteJavaslat(ctx, "bela", w.d.ID, gulyas.ID); err != nil {
		t.Fatalf("the adder deleting: %v", err)
	}
	expectErr(t, "deleting it again", h.App.DeleteJavaslat(ctx, "bela", w.d.ID, gulyas.ID), app.ErrNotFound)
	pizza := kajaAddJavaslat(t, w, "vera", vacsora.ID, "Pizza 2")
	if err := h.App.DeleteJavaslat(ctx, "anna", w.d.ID, pizza.ID); err != nil {
		t.Fatalf("the Szervezo deleting: %v", err)
	}

	// Javaslatok of another Esemeny are not found.
	other := propose(t, h, "anna", w.c.ID, 1)
	switchKiegeszito(t, h, "anna", other.ID, domain.Kaja, true)
	expectErr(t, "deleting through another Esemeny", h.App.DeleteJavaslat(ctx, "anna", other.ID, pizza.ID), app.ErrNotFound)
}

func TestJavaslatokHaveALimit(t *testing.T) {
	w := kajaWorld(t)
	vacsora := kajaAddEtkezes(t, w, "Vacsora")
	for n := 0; n < app.MaxJavaslatokPerEtkezes; n++ {
		kajaAddJavaslat(t, w, "bela", vacsora.ID, fmt.Sprintf("Étel %d", n))
	}
	_, err := w.h.App.AddJavaslat(context.Background(), "bela", w.d.ID, vacsora.ID, app.JavaslatInput{Name: "Eggyel több"})
	expectErr(t, "one Javaslat too many", err, app.ErrKajaLimit)
}

func TestApprovalVotingBacksManyJavaslatokEachAtMostOnce(t *testing.T) {
	w := kajaWorld(t)
	ctx := context.Background()
	h := w.h
	vacsora := kajaAddEtkezes(t, w, "Vacsora")
	gulyas := kajaAddJavaslat(t, w, "bela", vacsora.ID, "Gulyás")
	pizza := kajaAddJavaslat(t, w, "vera", vacsora.ID, "Pizza")

	// Anna backs both, and backing again changes nothing.
	kajaBack(t, w, "anna", gulyas.ID, true)
	kajaBack(t, w, "anna", pizza.ID, true)
	kajaBack(t, w, "anna", gulyas.ID, true)
	kajaBack(t, w, "bela", gulyas.ID, true)
	if got := kajaShown(kajaEtkezes(t, kajaOf(t, w, "anna"), vacsora.ID)); got != "Gulyás:1(Anna,bela) Pizza:2(Anna)" {
		t.Fatalf("after backing = %s", got)
	}
	if j := kajaEtkezes(t, kajaOf(t, w, "anna"), vacsora.ID).Javaslatok[1]; !j.Sajat {
		t.Fatalf("Anna's own backing isn't marked Sajat")
	}
	if j := kajaEtkezes(t, kajaOf(t, w, "vera"), vacsora.ID).Javaslatok[0]; j.Sajat {
		t.Fatalf("Vera sees Sajat on a Javaslat she doesn't back")
	}

	// Unbacking, also of something not backed (a no-op).
	kajaBack(t, w, "anna", pizza.ID, false)
	kajaBack(t, w, "anna", pizza.ID, false)
	kajaBack(t, w, "vera", gulyas.ID, false)
	if got := kajaShown(kajaEtkezes(t, kajaOf(t, w, "anna"), vacsora.ID)); got != "Gulyás:1(Anna,bela) Pizza:0()" {
		t.Fatalf("after unbacking = %s", got)
	}

	// Only Resztvevok, only while Veglegesitve.
	expectErr(t, "Cecil backing", h.App.SetSzavazat(ctx, "cecil", w.d.ID, gulyas.ID, app.SzavazatInput{Backed: true}), app.ErrNotResztvevo)
	expectErr(t, "an outsider backing", h.App.SetSzavazat(ctx, "dani", w.d.ID, gulyas.ID, app.SzavazatInput{Backed: true}), app.ErrNotFound)
	expectErr(t, "backing an unknown Javaslat", h.App.SetSzavazat(ctx, "anna", w.d.ID, "nope", app.SzavazatInput{Backed: true}), app.ErrNotFound)
	reopen(t, h, "anna", w.d.ID)
	expectErr(t, "backing once reopened", h.App.SetSzavazat(ctx, "vera", w.d.ID, gulyas.ID, app.SzavazatInput{Backed: true}), app.ErrClaimingClosed)
	expectErr(t, "unbacking once reopened", h.App.SetSzavazat(ctx, "anna", w.d.ID, gulyas.ID, app.SzavazatInput{}), app.ErrClaimingClosed)
	if got := kajaShown(kajaEtkezes(t, kajaOf(t, w, "anna"), vacsora.ID)); got != "Gulyás:1(Anna,bela) Pizza:0()" {
		t.Fatalf("the backings aren't frozen: %s", got)
	}
	// Setup goes on while the claims are frozen.
	if err := h.App.DeleteJavaslat(ctx, "bela", w.d.ID, gulyas.ID); err != nil {
		t.Fatalf("deleting a Javaslat in Egyeztetes: %v", err)
	}
}

func TestATagBacksForTheirNameOnlyVendeg(t *testing.T) {
	w := kajaWorld(t)
	ctx := context.Background()
	h := w.h
	vacsora := kajaAddEtkezes(t, w, "Vacsora")
	gulyas := kajaAddJavaslat(t, w, "anna", vacsora.ID, "Gulyás")
	kuzin, err := h.App.AddVendeg(ctx, "bela", w.d.ID, "Kuzin") // never answered: no Resztvevo
	if err != nil {
		t.Fatalf("AddVendeg: %v", err)
	}

	if err := h.App.SetSzavazat(ctx, "bela", w.d.ID, gulyas.ID, app.SzavazatInput{Backed: true, VendegID: w.nagyi.ID}); err != nil {
		t.Fatalf("Bela backing for Nagyi: %v", err)
	}
	if err := h.App.SetSzavazat(ctx, "bela", w.d.ID, gulyas.ID, app.SzavazatInput{Backed: true, VendegID: w.nagyi.ID}); err != nil {
		t.Fatalf("Bela backing for Nagyi again: %v", err)
	}
	kajaBack(t, w, "bela", gulyas.ID, true) // and for himself
	if got := kajaShown(kajaEtkezes(t, kajaOf(t, w, "vera"), vacsora.ID)); got != "Gulyás:1(Nagyi,bela)" {
		t.Fatalf("shown = %s, want Nagyi and Bela backing once each", got)
	}
	if backers := kajaEtkezes(t, kajaOf(t, w, "vera"), vacsora.ID).Javaslatok[0].Tamogatok; backers[0].Holder.VendegID != w.nagyi.ID {
		t.Fatalf("Nagyi's backing = %+v, want it held by her Vendeg id", backers[0])
	}

	expectErr(t, "Cecil backing for Nagyi", h.App.SetSzavazat(ctx, "cecil", w.d.ID, gulyas.ID, app.SzavazatInput{Backed: true, VendegID: w.nagyi.ID}), app.ErrNotPermitted)
	expectErr(t, "Vera backing for Nagyi", h.App.SetSzavazat(ctx, "vera", w.d.ID, gulyas.ID, app.SzavazatInput{Backed: true, VendegID: w.nagyi.ID}), app.ErrNotPermitted)
	expectErr(t, "Bela backing for a Vendeg who isn't a Resztvevo", h.App.SetSzavazat(ctx, "bela", w.d.ID, gulyas.ID, app.SzavazatInput{Backed: true, VendegID: kuzin.ID}), app.ErrNotResztvevo)
	expectErr(t, "Bela backing for an unknown Vendeg", h.App.SetSzavazat(ctx, "bela", w.d.ID, gulyas.ID, app.SzavazatInput{Backed: true, VendegID: "v1"}), app.ErrNotFound)

	if err := h.App.SetSzavazat(ctx, "bela", w.d.ID, gulyas.ID, app.SzavazatInput{VendegID: w.nagyi.ID}); err != nil {
		t.Fatalf("Bela unbacking for Nagyi: %v", err)
	}
	if got := kajaShown(kajaEtkezes(t, kajaOf(t, w, "vera"), vacsora.ID)); got != "Gulyás:1(bela)" {
		t.Fatalf("shown = %s", got)
	}
}

func TestJavaslatokAreRankedByHelyezesWithTiesSharingAPlace(t *testing.T) {
	w := kajaWorld(t)
	vacsora := kajaAddEtkezes(t, w, "Vacsora")
	// Added in this order, which is the order of equals.
	leves := kajaAddJavaslat(t, w, "anna", vacsora.ID, "Leves")
	gulyas := kajaAddJavaslat(t, w, "anna", vacsora.ID, "Gulyás")
	pizza := kajaAddJavaslat(t, w, "bela", vacsora.ID, "Pizza")
	teszta := kajaAddJavaslat(t, w, "vera", vacsora.ID, "Tészta")
	kajaAddJavaslat(t, w, "vera", vacsora.ID, "Saláta")

	if got := kajaShown(kajaEtkezes(t, kajaOf(t, w, "anna"), vacsora.ID)); got != "Leves:0() Gulyás:0() Pizza:0() Tészta:0() Saláta:0()" {
		t.Fatalf("without backers: %s, want no place for anyone", got)
	}

	for _, who := range []string{"anna", "bela", "vera"} {
		kajaBack(t, w, who, pizza.ID, true)
	}
	kajaBack(t, w, "anna", gulyas.ID, true)
	kajaBack(t, w, "bela", gulyas.ID, true)
	kajaBack(t, w, "anna", teszta.ID, true)
	kajaBack(t, w, "bela", teszta.ID, true)
	kajaBack(t, w, "vera", leves.ID, true)

	want := "Pizza:1(Anna,Vera,bela) Gulyás:2(Anna,bela) Tészta:2(Anna,bela) Leves:4(Vera) Saláta:0()"
	if got := kajaShown(kajaEtkezes(t, kajaOf(t, w, "cecil"), vacsora.ID)); got != want {
		t.Fatalf("ranking = %s\nwant      %s", got, want)
	}

	// Another Etkezes ranks on its own.
	reggeli := kajaAddEtkezes(t, w, "Reggeli")
	rantotta := kajaAddJavaslat(t, w, "bela", reggeli.ID, "Rántotta")
	kajaBack(t, w, "bela", rantotta.ID, true)
	if got := kajaShown(kajaEtkezes(t, kajaOf(t, w, "cecil"), reggeli.ID)); got != "Rántotta:1(bela)" {
		t.Fatalf("reggeli = %s", got)
	}
}

func TestOnlyTheSzervezoPicksChangesAndClearsTheWinner(t *testing.T) {
	w := kajaWorld(t)
	ctx := context.Background()
	h := w.h
	vacsora := kajaAddEtkezes(t, w, "Vacsora")
	reggeli := kajaAddEtkezes(t, w, "Reggeli")
	gulyas := kajaAddJavaslat(t, w, "bela", vacsora.ID, "Gulyás")
	pizza := kajaAddJavaslat(t, w, "vera", vacsora.ID, "Pizza")
	rantotta := kajaAddJavaslat(t, w, "bela", reggeli.ID, "Rántotta")
	winner := func(et domain.Etkezes) string {
		return kajaEtkezes(t, kajaOf(t, w, "cecil"), et.ID).NyertesJavaslatID
	}

	for _, who := range []string{"bela", "vera", "cecil"} {
		expectErr(t, who+" picking", h.App.SetNyertes(ctx, who, w.d.ID, vacsora.ID, gulyas.ID), app.ErrNotPermitted)
	}
	expectErr(t, "an outsider picking", h.App.SetNyertes(ctx, "dani", w.d.ID, vacsora.ID, gulyas.ID), app.ErrNotFound)
	if winner(vacsora) != "" {
		t.Fatalf("a refused pick set a winner")
	}

	// The winner needn't be the most backed.
	kajaBack(t, w, "bela", gulyas.ID, true)
	if err := h.App.SetNyertes(ctx, "anna", w.d.ID, vacsora.ID, pizza.ID); err != nil {
		t.Fatalf("picking: %v", err)
	}
	if winner(vacsora) != pizza.ID {
		t.Fatalf("winner = %q, want Pizza", winner(vacsora))
	}
	if err := h.App.SetNyertes(ctx, "anna", w.d.ID, vacsora.ID, gulyas.ID); err != nil {
		t.Fatalf("changing: %v", err)
	}
	if winner(vacsora) != gulyas.ID {
		t.Fatalf("winner = %q, want Gulyás", winner(vacsora))
	}
	// One winner per Etkezes: the other Etkezes is untouched.
	if winner(reggeli) != "" {
		t.Fatalf("Reggeli has a winner")
	}
	expectErr(t, "a Javaslat of another Etkezes", h.App.SetNyertes(ctx, "anna", w.d.ID, vacsora.ID, rantotta.ID), app.ErrNotFound)
	expectErr(t, "an unknown Javaslat", h.App.SetNyertes(ctx, "anna", w.d.ID, vacsora.ID, "nope"), app.ErrNotFound)
	expectErr(t, "an unknown Etkezes", h.App.SetNyertes(ctx, "anna", w.d.ID, "nope", gulyas.ID), app.ErrNotFound)
	if winner(vacsora) != gulyas.ID {
		t.Fatalf("a refused pick changed the winner to %q", winner(vacsora))
	}

	if err := h.App.SetNyertes(ctx, "anna", w.d.ID, vacsora.ID, ""); err != nil {
		t.Fatalf("clearing: %v", err)
	}
	if winner(vacsora) != "" {
		t.Fatalf("winner after clearing = %q", winner(vacsora))
	}

	// Deleting the winning Javaslat leaves the Etkezes without one.
	if err := h.App.SetNyertes(ctx, "anna", w.d.ID, vacsora.ID, pizza.ID); err != nil {
		t.Fatalf("picking: %v", err)
	}
	if err := h.App.DeleteJavaslat(ctx, "vera", w.d.ID, pizza.ID); err != nil {
		t.Fatalf("deleting the winner: %v", err)
	}
	if winner(vacsora) != "" {
		t.Fatalf("winner after deleting it = %q", winner(vacsora))
	}

	cancelEsemeny(t, h, "anna", w.d.ID)
	expectErr(t, "picking once Elmaradt", h.App.SetNyertes(ctx, "anna", w.d.ID, vacsora.ID, gulyas.ID), app.ErrSetupClosed)
}

func TestADropOutReleasesTheirSzavazatokButNotTheirJavaslatok(t *testing.T) {
	w := kajaWorld(t)
	vacsora := kajaAddEtkezes(t, w, "Vacsora")
	reggeli := kajaAddEtkezes(t, w, "Reggeli")
	gulyas := kajaAddJavaslat(t, w, "bela", vacsora.ID, "Gulyás")
	pizza := kajaAddJavaslat(t, w, "anna", vacsora.ID, "Pizza")
	rantotta := kajaAddJavaslat(t, w, "anna", reggeli.ID, "Rántotta")
	for _, j := range []domain.Javaslat{gulyas, pizza, rantotta} {
		kajaBack(t, w, "bela", j.ID, true)
	}
	kajaBack(t, w, "anna", pizza.ID, true)

	answer(t, w.h, "bela", w.d, 0, domain.Nem)

	k := kajaOf(t, w, "anna")
	if got := kajaShown(kajaEtkezes(t, k, vacsora.ID)); got != "Pizza:1(Anna) Gulyás:0()" {
		t.Fatalf("vacsora = %s, want Bela's Szavazatok gone and her Javaslat still there", got)
	}
	if got := kajaShown(kajaEtkezes(t, k, reggeli.ID)); got != "Rántotta:0()" {
		t.Fatalf("reggeli = %s", got)
	}
	dms := dropOutDMs(w.h)
	if len(dms) != 1 || dms[0].DropOut.Felszabadult != "3 kaja-szavazat" {
		t.Fatalf("drop-out DMs = %+v, want one freeing 3 kaja-szavazat", dms)
	}

	// Nothing freed, nothing mentioned: Vera never voted.
	answer(t, w.h, "vera", w.d, 0, domain.Nem)
	if dms := dropOutDMs(w.h); len(dms) != 2 || dms[1].DropOut.Felszabadult != "" {
		t.Fatalf("drop-out DMs = %+v, want the second to mention nothing freed", dms)
	}
}

func TestADropOutOfANameOnlyVendegReleasesTheirSzavazatok(t *testing.T) {
	w := kajaWorld(t)
	vacsora := kajaAddEtkezes(t, w, "Vacsora")
	gulyas := kajaAddJavaslat(t, w, "anna", vacsora.ID, "Gulyás")
	if err := w.h.App.SetSzavazat(context.Background(), "bela", w.d.ID, gulyas.ID, app.SzavazatInput{Backed: true, VendegID: w.nagyi.ID}); err != nil {
		t.Fatalf("backing for Nagyi: %v", err)
	}

	answerFor(t, w, "bela", w.nagyi, 0, domain.Nem)

	if got := kajaShown(kajaEtkezes(t, kajaOf(t, w, "anna"), vacsora.ID)); got != "Gulyás:0()" {
		t.Fatalf("vacsora = %s, want Nagyi's backing gone", got)
	}
	if dms := dropOutDMs(w.h); len(dms) != 1 || dms[0].DropOut.Felszabadult != "1 kaja-szavazat" {
		t.Fatalf("drop-out DMs = %+v", dms)
	}
}

func TestReConfirmingDropsTheSzavazatokOfNonResztvevokButKeepsJavaslatok(t *testing.T) {
	w := newVendegWorld(t)
	h := w.h
	switchKiegeszito(t, h, "anna", w.d.ID, domain.Kaja, true)
	// Bela and Cecil are free on both days, Anna only on the first.
	answer(t, h, "anna", w.d, 0, domain.Igen)
	answer(t, h, "bela", w.d, 0, domain.Igen)
	answer(t, h, "bela", w.d, 1, domain.Igen)
	answer(t, h, "cecil", w.d, 0, domain.Igen)
	answer(t, h, "cecil", w.d, 1, domain.Talan)
	confirm(t, h, "anna", w.d, 0)

	vacsora := kajaAddEtkezes(t, w, "Vacsora")
	gulyas := kajaAddJavaslat(t, w, "cecil", vacsora.ID, "Gulyás")
	for _, who := range []string{"anna", "bela", "cecil"} {
		kajaBack(t, w, who, gulyas.ID, true)
	}

	reopen(t, h, "anna", w.d.ID)
	if got := kajaShown(kajaEtkezes(t, kajaOf(t, w, "anna"), vacsora.ID)); got != "Gulyás:1(Anna,bela,cecil)" {
		t.Fatalf("frozen = %s, want the backings kept", got)
	}
	confirm(t, h, "anna", w.d, 1) // Anna said nothing about it, Cecil only talan

	got := kajaShown(kajaEtkezes(t, kajaOf(t, w, "bela"), vacsora.ID))
	if got != "Gulyás:1(bela)" {
		t.Fatalf("after re-confirming = %s, want only Bela's backing and Cecil's Javaslat", got)
	}
	if dms := dropOutDMs(h); len(dms) != 0 {
		t.Fatalf("drop-out DMs = %+v, want none for a re-confirmation", dms)
	}
}

func TestReleasingInASwitchedOffKajaIsSilent(t *testing.T) {
	w := kajaWorld(t)
	vacsora := kajaAddEtkezes(t, w, "Vacsora")
	gulyas := kajaAddJavaslat(t, w, "anna", vacsora.ID, "Gulyás")
	kajaBack(t, w, "bela", gulyas.ID, true)
	switchKiegeszito(t, w.h, "anna", w.d.ID, domain.Kaja, false)

	answer(t, w.h, "bela", w.d, 0, domain.Nem)

	if dms := dropOutDMs(w.h); len(dms) != 1 || dms[0].DropOut.Felszabadult != "" {
		t.Fatalf("drop-out DMs = %+v, want one that mentions nothing freed", dms)
	}
	switchKiegeszito(t, w.h, "anna", w.d.ID, domain.Kaja, true)
	if got := kajaShown(kajaEtkezes(t, kajaOf(t, w, "anna"), vacsora.ID)); got != "Gulyás:0()" {
		t.Fatalf("vacsora = %s", got)
	}
}

func TestATagLeavingTheCsoportLosesTheirSzavazatok(t *testing.T) {
	w := kajaWorld(t)
	vacsora := kajaAddEtkezes(t, w, "Vacsora")
	gulyas := kajaAddJavaslat(t, w, "anna", vacsora.ID, "Gulyás")
	kajaBack(t, w, "bela", gulyas.ID, true)
	kajaBack(t, w, "anna", gulyas.ID, true)

	if err := w.h.App.LeaveCsoport(context.Background(), "bela", w.c.ID); err != nil {
		t.Fatalf("LeaveCsoport: %v", err)
	}
	if got := kajaShown(kajaEtkezes(t, kajaOf(t, w, "anna"), vacsora.ID)); got != "Gulyás:1(Anna)" {
		t.Fatalf("vacsora = %s, want Bela's backing gone", got)
	}
}

func TestTheEsemenyMessageSummarisesKaja(t *testing.T) {
	h := apptest.New(t)
	c := csoportOf(t, h, "bela")
	linkCsatorna(t, h, c.ID)
	e := propose(t, h, "anna", c.ID, 1)
	d := detail(t, h, "anna", e.ID)
	lastSummary := func() string {
		t.Helper()
		edits := h.Discord.Edits()
		if len(edits) == 0 {
			t.Fatalf("no edits")
		}
		return edits[len(edits)-1].Message.KiegeszitoSummary
	}
	ctx := context.Background()

	switchKiegeszito(t, h, "anna", e.ID, domain.Kaja, true)
	if got := lastSummary(); got != "" {
		t.Fatalf("summary without Etkezesek = %q, want none", got)
	}
	vacsora, err := h.App.AddEtkezes(ctx, "anna", e.ID, "Vacsora")
	if err != nil {
		t.Fatalf("AddEtkezes: %v", err)
	}
	if got := lastSummary(); got != "🍽 1 étkezés, 0 eldöntve" {
		t.Fatalf("summary = %q", got)
	}
	reggeli, err := h.App.AddEtkezes(ctx, "anna", e.ID, "Reggeli")
	if err != nil {
		t.Fatalf("AddEtkezes: %v", err)
	}
	if got := lastSummary(); got != "🍽 2 étkezés, 0 eldöntve" {
		t.Fatalf("summary = %q", got)
	}
	answer(t, h, "bela", d, 0, domain.Igen)
	confirm(t, h, "anna", d, 0)
	j, err := h.App.AddJavaslat(ctx, "bela", e.ID, vacsora.ID, app.JavaslatInput{Name: "Gulyás"})
	if err != nil {
		t.Fatalf("AddJavaslat: %v", err)
	}
	if err := h.App.SetNyertes(ctx, "anna", e.ID, vacsora.ID, j.ID); err != nil {
		t.Fatalf("SetNyertes: %v", err)
	}
	if got := lastSummary(); got != "🍽 2 étkezés, 1 eldöntve" {
		t.Fatalf("summary with a winner = %q", got)
	}
	if err := h.App.DeleteEtkezes(ctx, "anna", e.ID, reggeli.ID); err != nil {
		t.Fatalf("DeleteEtkezes: %v", err)
	}
	if got := lastSummary(); got != "🍽 1 étkezés, 1 eldöntve" {
		t.Fatalf("summary after deleting = %q", got)
	}
	switchKiegeszito(t, h, "anna", e.ID, domain.Kaja, false)
	if got := lastSummary(); got != "" {
		t.Fatalf("summary once switched off = %q, want none", got)
	}
}
