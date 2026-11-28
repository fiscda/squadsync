package httpapi_test

import (
	"net/http"
	"testing"
)

type kajaResp struct {
	Etkezesek []struct {
		ID                string `json:"id"`
		Name              string `json:"name"`
		NyertesJavaslatID string `json:"nyertesJavaslatId"`
		Javaslatok        []struct {
			ID        string `json:"id"`
			Name      string `json:"name"`
			Note      string `json:"note"`
			AddedBy   string `json:"addedBy"`
			Helyezes  int    `json:"helyezes"`
			Sajat     bool   `json:"sajat"`
			CanDelete bool   `json:"canDelete"`
			Tamogatok []struct {
				FelhasznaloID string `json:"felhasznaloId"`
				VendegID      string `json:"vendegId"`
				Name          string `json:"name"`
			} `json:"tamogatok"`
		} `json:"javaslatok"`
	} `json:"etkezesek"`
	CanSetup bool `json:"canSetup"`
	CanClaim bool `json:"canClaim"`
}

type idResp struct {
	ID string `json:"id"`
}

func TestKajaOverHTTP(t *testing.T) {
	api, esemenyID, idopontok := lifecycleSetup(t)
	base := "/esemeny/" + esemenyID + "/kaja"
	expectStatus(t, call(t, api, http.MethodGet, base, "", as("anna")), http.StatusConflict) // off
	expectStatus(t, call(t, api, http.MethodPut, "/esemeny/"+esemenyID+"/kiegeszito/kaja", `{"enabled":true}`, as("anna")), http.StatusNoContent)

	// Setup in Egyeztetes: only the Szervezo.
	rec := call(t, api, http.MethodPost, base+"/etkezes", `{"name":"Szombat vacsora"}`, as("bela"))
	expectStatus(t, rec, http.StatusForbidden)
	if c := errorCode(t, rec); c != "not_permitted" {
		t.Fatalf("code = %q, want not_permitted", c)
	}
	expectStatus(t, call(t, api, http.MethodPost, base+"/etkezes", `{"name":"x"}`, as("dani")), http.StatusNotFound)
	expectStatus(t, call(t, api, http.MethodPost, base+"/etkezes", `{"name":" "}`, as("anna")), http.StatusBadRequest)
	expectStatus(t, call(t, api, http.MethodPost, base+"/etkezes", `nope`, as("anna")), http.StatusBadRequest)
	vacsora := decode[idResp](t, call(t, api, http.MethodPost, base+"/etkezes", `{"name":"Szombat vacsora"}`, as("anna")))
	reggeli := decode[idResp](t, call(t, api, http.MethodPost, base+"/etkezes", `{"name":"Vasárnap reggeli"}`, as("anna")))
	expectStatus(t, call(t, api, http.MethodPut, base+"/etkezes/"+reggeli.ID, `{"name":"Reggeli"}`, as("anna")), http.StatusNoContent)
	expectStatus(t, call(t, api, http.MethodPut, base+"/etkezes/"+reggeli.ID, `{"name":"Reggeli"}`, as("bela")), http.StatusForbidden)
	expectStatus(t, call(t, api, http.MethodPut, base+"/etkezes/nope", `{"name":"Reggeli"}`, as("anna")), http.StatusNotFound)
	expectStatus(t, call(t, api, http.MethodPut, base+"/etkezes/"+reggeli.ID+"/hely", `{"direction":-1}`, as("anna")), http.StatusNoContent)
	expectStatus(t, call(t, api, http.MethodPut, base+"/etkezes/"+reggeli.ID+"/hely", `{"direction":5}`, as("anna")), http.StatusBadRequest)
	k := decode[kajaResp](t, call(t, api, http.MethodGet, base, "", as("bela")))
	if len(k.Etkezesek) != 2 || k.Etkezesek[0].Name != "Reggeli" || k.Etkezesek[1].Name != "Szombat vacsora" || k.CanSetup || k.CanClaim {
		t.Fatalf("kaja = %+v, want Reggeli first, and Bela with no rights yet", k)
	}

	// Javaslatok and backing wait for Veglegesitve.
	rec = call(t, api, http.MethodPost, base+"/etkezes/"+vacsora.ID+"/javaslat", `{"name":"Gulyás"}`, as("bela"))
	expectStatus(t, rec, http.StatusConflict)
	if c := errorCode(t, rec); c != "claiming_closed" {
		t.Fatalf("code = %q, want claiming_closed", c)
	}
	expectStatus(t, call(t, api, http.MethodPut, "/esemeny/"+esemenyID+"/idopont/"+idopontok[0]+"/visszajelzes", `{"valasz":"igen"}`, as("bela")), http.StatusNoContent)
	expectStatus(t, call(t, api, http.MethodPost, "/esemeny/"+esemenyID+"/veglegesites", `{"idopontId":"`+idopontok[0]+`"}`, as("anna")), http.StatusNoContent)

	rec = call(t, api, http.MethodPost, base+"/etkezes/"+vacsora.ID+"/javaslat", `{"name":"Gulyás","note":"bográcsban"}`, as("bela"))
	expectStatus(t, rec, http.StatusCreated)
	gulyas := decode[idResp](t, rec)
	pizza := decode[idResp](t, call(t, api, http.MethodPost, base+"/etkezes/"+vacsora.ID+"/javaslat", `{"name":"Pizza"}`, as("bela")))
	rec = call(t, api, http.MethodPost, base+"/etkezes/"+vacsora.ID+"/javaslat", `{"name":"Lángos"}`, as("anna"))
	expectStatus(t, rec, http.StatusForbidden) // Anna didn't say igen
	if c := errorCode(t, rec); c != "not_resztvevo" {
		t.Fatalf("code = %q, want not_resztvevo", c)
	}
	expectStatus(t, call(t, api, http.MethodPost, base+"/etkezes/"+vacsora.ID+"/javaslat", `{"name":""}`, as("bela")), http.StatusBadRequest)
	expectStatus(t, call(t, api, http.MethodPost, base+"/etkezes/nope/javaslat", `{"name":"x"}`, as("bela")), http.StatusNotFound)

	// Approval backing.
	szavazat := func(who, javaslatID, body string) int {
		return call(t, api, http.MethodPut, base+"/javaslat/"+javaslatID+"/szavazat", body, as(who)).Code
	}
	if c := szavazat("bela", gulyas.ID, `{"backed":true}`); c != http.StatusNoContent {
		t.Fatalf("backing = %d", c)
	}
	if c := szavazat("bela", gulyas.ID, `{"backed":true}`); c != http.StatusNoContent {
		t.Fatalf("backing again = %d", c)
	}
	if c := szavazat("bela", pizza.ID, `{"backed":true}`); c != http.StatusNoContent {
		t.Fatalf("backing a second Javaslat = %d", c)
	}
	if c := szavazat("anna", gulyas.ID, `{"backed":true}`); c != http.StatusForbidden {
		t.Fatalf("a non-Resztvevo backing = %d, want 403", c)
	}
	if c := szavazat("bela", "nope", `{"backed":true}`); c != http.StatusNotFound {
		t.Fatalf("backing an unknown Javaslat = %d, want 404", c)
	}
	// A name-only Vendeg, backed by their Tag.
	v := decode[idResp](t, call(t, api, http.MethodPost, "/esemeny/"+esemenyID+"/vendeg", `{"name":"Nagyi"}`, as("bela")))
	expectStatus(t, call(t, api, http.MethodPut, "/esemeny/"+esemenyID+"/idopont/"+idopontok[0]+"/vendeg/"+v.ID+"/visszajelzes", `{"valasz":"igen"}`, as("bela")), http.StatusNoContent)
	if c := szavazat("bela", gulyas.ID, `{"backed":true,"vendegId":"`+v.ID+`"}`); c != http.StatusNoContent {
		t.Fatalf("backing for Nagyi = %d", c)
	}
	if c := szavazat("anna", gulyas.ID, `{"backed":true,"vendegId":"`+v.ID+`"}`); c != http.StatusForbidden {
		t.Fatalf("backing for someone else's Vendeg = %d, want 403", c)
	}

	k = decode[kajaResp](t, call(t, api, http.MethodGet, base, "", as("bela")))
	var et = k.Etkezesek[1]
	if et.ID != vacsora.ID || len(et.Javaslatok) != 2 || !k.CanClaim {
		t.Fatalf("kaja = %+v", k)
	}
	first, second := et.Javaslatok[0], et.Javaslatok[1]
	if first.Name != "Gulyás" || first.Helyezes != 1 || len(first.Tamogatok) != 2 || !first.Sajat || !first.CanDelete || first.Note != "bográcsban" ||
		first.Tamogatok[0].Name != "Béla" && first.Tamogatok[1].Name != "Béla" ||
		second.Name != "Pizza" || second.Helyezes != 2 || len(second.Tamogatok) != 1 {
		t.Fatalf("javaslatok = %+v", et.Javaslatok)
	}
	vendegBacker := false
	for _, s := range first.Tamogatok {
		vendegBacker = vendegBacker || (s.VendegID == v.ID && s.Name == "Nagyi")
	}
	if !vendegBacker {
		t.Fatalf("Nagyi's backing isn't in %+v", first.Tamogatok)
	}
	if c := szavazat("bela", pizza.ID, `{"backed":false}`); c != http.StatusNoContent {
		t.Fatalf("unbacking = %d", c)
	}

	// The winner.
	nyertes := base + "/etkezes/" + vacsora.ID + "/nyertes"
	expectStatus(t, call(t, api, http.MethodPut, nyertes, `{"javaslatId":"`+pizza.ID+`"}`, as("bela")), http.StatusForbidden)
	expectStatus(t, call(t, api, http.MethodPut, nyertes, `{"javaslatId":"nope"}`, as("anna")), http.StatusNotFound)
	expectStatus(t, call(t, api, http.MethodPut, nyertes, `{"javaslatId":"`+pizza.ID+`"}`, as("anna")), http.StatusNoContent)
	k = decode[kajaResp](t, call(t, api, http.MethodGet, base, "", as("bela")))
	if k.Etkezesek[1].NyertesJavaslatID != pizza.ID || k.Etkezesek[1].Javaslatok[1].Helyezes != 0 {
		t.Fatalf("kaja = %+v, want Pizza the winner with no place", k.Etkezesek[1])
	}
	expectStatus(t, call(t, api, http.MethodPut, nyertes, `{"javaslatId":""}`, as("anna")), http.StatusNoContent)
	k = decode[kajaResp](t, call(t, api, http.MethodGet, base, "", as("anna")))
	if k.Etkezesek[1].NyertesJavaslatID != "" || !k.CanSetup {
		t.Fatalf("kaja = %+v, want no winner and CanSetup for the Szervezo", k)
	}

	// Deleting.
	expectStatus(t, call(t, api, http.MethodDelete, base+"/javaslat/"+pizza.ID, "", as("anna")), http.StatusNoContent)
	expectStatus(t, call(t, api, http.MethodDelete, base+"/javaslat/"+pizza.ID, "", as("anna")), http.StatusNotFound)
	expectStatus(t, call(t, api, http.MethodDelete, base+"/etkezes/"+vacsora.ID, "", as("bela")), http.StatusForbidden)
	expectStatus(t, call(t, api, http.MethodDelete, base+"/etkezes/"+vacsora.ID, "", as("anna")), http.StatusNoContent)
	expectStatus(t, call(t, api, http.MethodDelete, base+"/etkezes/"+vacsora.ID, "", as("anna")), http.StatusNotFound)
	k = decode[kajaResp](t, call(t, api, http.MethodGet, base, "", as("anna")))
	if len(k.Etkezesek) != 1 || k.Etkezesek[0].Name != "Reggeli" {
		t.Fatalf("kaja = %+v", k)
	}

	// Switched off, it is hidden.
	expectStatus(t, call(t, api, http.MethodPut, "/esemeny/"+esemenyID+"/kiegeszito/kaja", `{"enabled":false}`, as("anna")), http.StatusNoContent)
	rec = call(t, api, http.MethodGet, base, "", as("anna"))
	expectStatus(t, rec, http.StatusConflict)
	if c := errorCode(t, rec); c != "kiegeszito_off" {
		t.Fatalf("code = %q, want kiegeszito_off", c)
	}
}

func TestKajaLimitHasItsOwnCodeOverHTTP(t *testing.T) {
	api, esemenyID, _ := lifecycleSetup(t)
	base := "/esemeny/" + esemenyID + "/kaja/etkezes"
	expectStatus(t, call(t, api, http.MethodPut, "/esemeny/"+esemenyID+"/kiegeszito/kaja", `{"enabled":true}`, as("anna")), http.StatusNoContent)
	for n := 0; n < 30; n++ {
		expectStatus(t, call(t, api, http.MethodPost, base, `{"name":"Étkezés"}`, as("anna")), http.StatusCreated)
	}
	rec := call(t, api, http.MethodPost, base, `{"name":"Egy több"}`, as("anna"))
	expectStatus(t, rec, http.StatusConflict)
	if c := errorCode(t, rec); c != "kaja_limit" {
		t.Fatalf("code = %q, want kaja_limit", c)
	}
}
