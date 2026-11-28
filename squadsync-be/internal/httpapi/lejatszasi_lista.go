package httpapi

import (
	"errors"
	"net/http"
	"time"

	"squadsync-be/internal/app"
	"squadsync-be/internal/domain"
)

func (s *server) registerLejatszasiLista(mux *http.ServeMux) {
	mux.HandleFunc("GET /esemeny/{id}/lejatszasi-lista", withFelhasznalo(s.getLejatszasiLista))
	mux.HandleFunc("POST /esemeny/{id}/lejatszasi-lista/dal", withFelhasznalo(s.addDal))
	mux.HandleFunc("DELETE /esemeny/{id}/lejatszasi-lista/dal/{dalID}", withFelhasznalo(s.removeDal))
}

// The wire forms below are kept in sync by hand with
// squadsync-fe/src/lib/kiegeszito/lejatszasi_lista.ts.

type dalJSON struct {
	ID      string `json:"id"`
	TrackID string `json:"trackId"`
	// SpotifyURL opens the track in Spotify.
	SpotifyURL string `json:"spotifyUrl"`
	// Cim and Eloadok are "" until Spotify told them.
	Cim         string `json:"cim"`
	Eloadok     string `json:"eloadok"`
	AddedBy     string `json:"addedBy"`
	AddedByName string `json:"addedByName"`
	// Felkerult tells whether it is on the Spotify playlist yet.
	Felkerult bool      `json:"felkerult"`
	CreatedAt time.Time `json:"createdAt"`
	CanRemove bool      `json:"canRemove"`
}

type lejatszasiListaJSON struct {
	Configured bool `json:"configured"`
	// PlaylistURL is "" while the playlist is being created.
	PlaylistURL string    `json:"playlistUrl"`
	Dalok       []dalJSON `json:"dalok"`
	CanAdd      bool      `json:"canAdd"`
}

func toDalJSON(d domain.Dal, canRemove bool) dalJSON {
	return dalJSON{
		ID: d.ID, TrackID: d.TrackID, SpotifyURL: d.SpotifyURL(), Cim: d.Cim, Eloadok: d.Eloadok,
		AddedBy: d.AddedBy, AddedByName: d.AddedByName, Felkerult: d.FelkerultAt != nil,
		CreatedAt: d.CreatedAt, CanRemove: canRemove,
	}
}

func (s *server) getLejatszasiLista(w http.ResponseWriter, r *http.Request, felhasznaloID string) {
	l, err := s.app.LejatszasiLista(r.Context(), felhasznaloID, r.PathValue("id"))
	if err != nil {
		s.writeLejatszasiListaError(w, r, err)
		return
	}
	out := lejatszasiListaJSON{Configured: l.Configured, Dalok: make([]dalJSON, 0, len(l.Dalok)), CanAdd: l.CanAdd}
	if l.Playlist != nil {
		out.PlaylistURL = l.Playlist.URL
	}
	for _, d := range l.Dalok {
		out.Dalok = append(out.Dalok, toDalJSON(d.Dal, d.CanRemove))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *server) addDal(w http.ResponseWriter, r *http.Request, felhasznaloID string) {
	var body struct {
		// Link is a Spotify track link or URI.
		Link string `json:"link"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	d, err := s.app.AddDal(r.Context(), felhasznaloID, r.PathValue("id"), body.Link)
	if err != nil {
		s.writeLejatszasiListaError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toDalJSON(d, true))
}

func (s *server) removeDal(w http.ResponseWriter, r *http.Request, felhasznaloID string) {
	if err := s.app.RemoveDal(r.Context(), felhasznaloID, r.PathValue("id"), r.PathValue("dalID")); err != nil {
		s.writeLejatszasiListaError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) writeLejatszasiListaError(w http.ResponseWriter, r *http.Request, err error) {
	// 409 rather than 400 for a bad link, so the web words it with its code.
	for _, c := range []struct {
		err    error
		status int
		code   string
	}{
		{app.ErrSpotifyNotConfigured, http.StatusConflict, "lejatszasi_lista_nincs_beallitva"},
		{app.ErrDalLink, http.StatusConflict, "lejatszasi_lista_rossz_link"},
		{app.ErrDalNotFound, http.StatusConflict, "lejatszasi_lista_nincs_ilyen_dal"},
		{app.ErrDalDuplicate, http.StatusConflict, "lejatszasi_lista_duplikalt"},
		{app.ErrDalClosed, http.StatusConflict, "lejatszasi_lista_closed"},
		{app.ErrTooManyDalok, http.StatusConflict, "lejatszasi_lista_tele"},
		{app.ErrNotResztvevo, http.StatusForbidden, "lejatszasi_lista_not_resztvevo"},
	} {
		if errors.Is(err, c.err) {
			writeCodedError(w, c.status, err, c.code)
			return
		}
	}
	s.writeKiegeszitoError(w, r, err)
}
