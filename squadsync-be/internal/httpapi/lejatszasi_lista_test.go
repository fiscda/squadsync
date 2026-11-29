package httpapi_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"testing"

	"squadsync-be/internal/apptest"
	"squadsync-be/internal/httpapi"
)

type lejatszasiListaResp struct {
	Configured  bool   `json:"configured"`
	PlaylistURL string `json:"playlistUrl"`
	Dalok       []struct {
		ID          string `json:"id"`
		TrackID     string `json:"trackId"`
		SpotifyURL  string `json:"spotifyUrl"`
		Cim         string `json:"cim"`
		Eloadok     string `json:"eloadok"`
		AddedByName string `json:"addedByName"`
		Felkerult   bool   `json:"felkerult"`
		CanRemove   bool   `json:"canRemove"`
	} `json:"dalok"`
	CanAdd bool `json:"canAdd"`
}

const trackID = "4uLU6hMCjMI75M1A2tKUQC"

func TestLejatszasiListaOverHTTP(t *testing.T) {
	h := apptest.New(t)
	ctx := context.Background()
	api := httpapi.New(h.App, secret, slog.New(slog.NewTextHandler(io.Discard, nil)))
	login(t, api, "anna", "111", "Anna")
	login(t, api, "bela", "222", "Béla")
	login(t, api, "dani", "444", "Dani")
	c := decode[csoportResp](t, call(t, api, http.MethodPost, "/csoport", `{"name":"Péntek esték"}`, as("anna")))
	m := decode[meghivoResp](t, call(t, api, http.MethodPost, "/csoport/"+c.ID+"/meghivo", "", as("anna")))
	expectStatus(t, call(t, api, http.MethodPost, "/csoport-meghivo/"+m.Token+"/join", "", as("bela")), http.StatusOK)
	e := decode[esemenyResp](t, call(t, api, http.MethodPost, "/csoport/"+c.ID+"/esemeny", proposal, as("anna")))
	d := decode[allapotResp](t, call(t, api, http.MethodGet, "/esemeny/"+e.ID, "", as("anna")))
	base := "/esemeny/" + e.ID + "/lejatszasi-lista"
	runJobs := func() {
		t.Helper()
		for range 3 {
			if err := h.App.RunDueJobs(ctx); err != nil {
				t.Fatalf("RunDueJobs: %v", err)
			}
		}
	}

	expectStatus(t, call(t, api, http.MethodGet, base, "", as("bela")), http.StatusConflict)
	expectStatus(t, call(t, api, http.MethodPut, "/esemeny/"+e.ID+"/kiegeszito/lejatszasi_lista", `{"enabled":true}`, as("anna")), http.StatusNoContent)
	expectStatus(t, call(t, api, http.MethodGet, base, "", as("dani")), http.StatusNotFound)

	addBody := `{"link":"https://open.spotify.com/track/` + trackID + `?si=x"}`
	rec := call(t, api, http.MethodPost, base+"/dal", addBody, as("bela"))
	expectStatus(t, rec, http.StatusConflict)
	if got := decode[errorResp](t, rec); got.Code != "lejatszasi_lista_closed" {
		t.Fatalf("code in Egyeztetes = %q, want lejatszasi_lista_closed", got.Code)
	}

	expectStatus(t, call(t, api, http.MethodPut, "/esemeny/"+e.ID+"/idopont/"+d.Idopontok[0].ID+"/visszajelzes", `{"valasz":"igen"}`, as("bela")), http.StatusNoContent)
	expectStatus(t, call(t, api, http.MethodPost, "/esemeny/"+e.ID+"/veglegesites", `{"idopontId":"`+d.Idopontok[0].ID+`"}`, as("anna")), http.StatusNoContent)
	runJobs()

	rec = call(t, api, http.MethodPost, base+"/dal", addBody, as("anna"))
	expectStatus(t, rec, http.StatusForbidden)
	if got := decode[errorResp](t, rec); got.Code != "lejatszasi_lista_not_resztvevo" {
		t.Fatalf("code for a non-Resztvevo = %q", got.Code)
	}
	rec = call(t, api, http.MethodPost, base+"/dal", `{"link":"valami"}`, as("bela"))
	expectStatus(t, rec, http.StatusConflict)
	if got := decode[errorResp](t, rec); got.Code != "lejatszasi_lista_rossz_link" {
		t.Fatalf("code for a bad link = %q", got.Code)
	}
	expectStatus(t, call(t, api, http.MethodPost, base+"/dal", `nope`, as("bela")), http.StatusBadRequest)

	rec = call(t, api, http.MethodPost, base+"/dal", addBody, as("bela"))
	expectStatus(t, rec, http.StatusCreated)
	if got := decode[struct {
		AddedByName string `json:"addedByName"`
		TrackID     string `json:"trackId"`
	}](t, rec); got.AddedByName != "Béla" || got.TrackID != trackID {
		t.Fatalf("add response = %+v, want Béla's track", got)
	}
	rec = call(t, api, http.MethodPost, base+"/dal", `{"link":"spotify:track:`+trackID+`"}`, as("bela"))
	expectStatus(t, rec, http.StatusConflict)
	if got := decode[errorResp](t, rec); got.Code != "lejatszasi_lista_duplikalt" {
		t.Fatalf("code for a duplicate = %q", got.Code)
	}
	runJobs()

	l := decode[lejatszasiListaResp](t, call(t, api, http.MethodGet, base, "", as("bela")))
	if !l.Configured || l.PlaylistURL != "https://open.spotify.com/playlist/playlist-1" || !l.CanAdd || len(l.Dalok) != 1 {
		t.Fatalf("lista = %+v", l)
	}
	dal := l.Dalok[0]
	if dal.TrackID != trackID || dal.SpotifyURL != "https://open.spotify.com/track/"+trackID || dal.Cim != "Dal "+trackID ||
		dal.AddedByName != "Béla" || !dal.Felkerult || !dal.CanRemove {
		t.Fatalf("dal = %+v", dal)
	}

	expectStatus(t, call(t, api, http.MethodDelete, base+"/dal/nope", "", as("bela")), http.StatusNotFound)
	expectStatus(t, call(t, api, http.MethodDelete, base+"/dal/"+dal.ID, "", as("bela")), http.StatusNoContent)
	runJobs()
	if got := h.Spotify.Items("playlist-1"); len(got) != 0 {
		t.Fatalf("playlist items = %v, want none", got)
	}
}
