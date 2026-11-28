package httpapi

import (
	"errors"
	"net/http"
	"time"

	"squadsync-be/internal/app"
)

func (s *server) registerKaja(mux *http.ServeMux) {
	mux.HandleFunc("GET /esemeny/{id}/kaja", withFelhasznalo(s.getKaja))
	mux.HandleFunc("POST /esemeny/{id}/kaja/etkezes", withFelhasznalo(s.addEtkezes))
	mux.HandleFunc("PUT /esemeny/{id}/kaja/etkezes/{etkezesID}", withFelhasznalo(s.renameEtkezes))
	mux.HandleFunc("DELETE /esemeny/{id}/kaja/etkezes/{etkezesID}", withFelhasznalo(s.deleteEtkezes))
	mux.HandleFunc("PUT /esemeny/{id}/kaja/etkezes/{etkezesID}/hely", withFelhasznalo(s.moveEtkezes))
	mux.HandleFunc("PUT /esemeny/{id}/kaja/etkezes/{etkezesID}/nyertes", withFelhasznalo(s.setNyertes))
	mux.HandleFunc("POST /esemeny/{id}/kaja/etkezes/{etkezesID}/javaslat", withFelhasznalo(s.addJavaslat))
	mux.HandleFunc("DELETE /esemeny/{id}/kaja/javaslat/{javaslatID}", withFelhasznalo(s.deleteJavaslat))
	mux.HandleFunc("PUT /esemeny/{id}/kaja/javaslat/{javaslatID}/szavazat", withFelhasznalo(s.setSzavazat))
}

// The wire forms below are kept in sync by hand with
// squadsync-fe/src/lib/kiegeszito/kaja.ts.

type szavazatJSON struct {
	FelhasznaloID string `json:"felhasznaloId"`
	// VendegID is a name-only Vendeg's id, "" otherwise.
	VendegID string `json:"vendegId"`
	Name     string `json:"name"`
}

type javaslatJSON struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Note        string    `json:"note"`
	AddedBy     string    `json:"addedBy"`
	AddedByName string    `json:"addedByName"`
	CreatedAt   time.Time `json:"createdAt"`
}

type javaslatAllasJSON struct {
	javaslatJSON
	// Helyezes is the place, 0 while nobody backs it.
	Helyezes  int            `json:"helyezes"`
	Tamogatok []szavazatJSON `json:"tamogatok"`
	Sajat     bool           `json:"sajat"`
	CanDelete bool           `json:"canDelete"`
}

type etkezesAllasJSON struct {
	ID                string              `json:"id"`
	Name              string              `json:"name"`
	NyertesJavaslatID string              `json:"nyertesJavaslatId"`
	Javaslatok        []javaslatAllasJSON `json:"javaslatok"`
}

type kajaJSON struct {
	Etkezesek []etkezesAllasJSON `json:"etkezesek"`
	CanSetup  bool               `json:"canSetup"`
	CanClaim  bool               `json:"canClaim"`
}

func (s *server) getKaja(w http.ResponseWriter, r *http.Request, felhasznaloID string) {
	k, err := s.app.Kaja(r.Context(), felhasznaloID, r.PathValue("id"))
	if err != nil {
		s.writeKajaError(w, r, err)
		return
	}
	out := kajaJSON{Etkezesek: make([]etkezesAllasJSON, 0, len(k.Etkezesek)), CanSetup: k.CanSetup, CanClaim: k.CanClaim}
	for _, et := range k.Etkezesek {
		allas := etkezesAllasJSON{
			ID: et.ID, Name: et.Name, NyertesJavaslatID: et.NyertesJavaslatID,
			Javaslatok: make([]javaslatAllasJSON, 0, len(et.Javaslatok)),
		}
		for _, j := range et.Javaslatok {
			ja := javaslatAllasJSON{
				javaslatJSON: javaslatJSON{
					ID: j.ID, Name: j.Name, Note: j.Note, AddedBy: j.AddedBy, AddedByName: j.AddedByName, CreatedAt: j.CreatedAt,
				},
				Helyezes:  int(j.Helyezes),
				Tamogatok: make([]szavazatJSON, 0, len(j.Tamogatok)),
				Sajat:     j.Sajat,
				CanDelete: j.CanDelete,
			}
			for _, t := range j.Tamogatok {
				ja.Tamogatok = append(ja.Tamogatok, szavazatJSON{FelhasznaloID: t.Holder.FelhasznaloID, VendegID: t.Holder.VendegID, Name: t.Name})
			}
			allas.Javaslatok = append(allas.Javaslatok, ja)
		}
		out.Etkezesek = append(out.Etkezesek, allas)
	}
	writeJSON(w, http.StatusOK, out)
}

type etkezesInputJSON struct {
	Name string `json:"name"`
}

func (s *server) addEtkezes(w http.ResponseWriter, r *http.Request, felhasznaloID string) {
	var body etkezesInputJSON
	if !decodeJSON(w, r, &body) {
		return
	}
	et, err := s.app.AddEtkezes(r.Context(), felhasznaloID, r.PathValue("id"), body.Name)
	if err != nil {
		s.writeKajaError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": et.ID, "name": et.Name})
}

func (s *server) renameEtkezes(w http.ResponseWriter, r *http.Request, felhasznaloID string) {
	var body etkezesInputJSON
	if !decodeJSON(w, r, &body) {
		return
	}
	if err := s.app.RenameEtkezes(r.Context(), felhasznaloID, r.PathValue("id"), r.PathValue("etkezesID"), body.Name); err != nil {
		s.writeKajaError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) deleteEtkezes(w http.ResponseWriter, r *http.Request, felhasznaloID string) {
	if err := s.app.DeleteEtkezes(r.Context(), felhasznaloID, r.PathValue("id"), r.PathValue("etkezesID")); err != nil {
		s.writeKajaError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) moveEtkezes(w http.ResponseWriter, r *http.Request, felhasznaloID string) {
	var body struct {
		// Direction is -1 (up) or 1 (down).
		Direction int `json:"direction"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if err := s.app.MoveEtkezes(r.Context(), felhasznaloID, r.PathValue("id"), r.PathValue("etkezesID"), body.Direction); err != nil {
		s.writeKajaError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) setNyertes(w http.ResponseWriter, r *http.Request, felhasznaloID string) {
	var body struct {
		// JavaslatID is the winner; "" clears it.
		JavaslatID string `json:"javaslatId"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	if err := s.app.SetNyertes(r.Context(), felhasznaloID, r.PathValue("id"), r.PathValue("etkezesID"), body.JavaslatID); err != nil {
		s.writeKajaError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) addJavaslat(w http.ResponseWriter, r *http.Request, felhasznaloID string) {
	var body struct {
		Name string `json:"name"`
		Note string `json:"note"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	j, err := s.app.AddJavaslat(r.Context(), felhasznaloID, r.PathValue("id"), r.PathValue("etkezesID"),
		app.JavaslatInput{Name: body.Name, Note: body.Note})
	if err != nil {
		s.writeKajaError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, javaslatJSON{
		ID: j.ID, Name: j.Name, Note: j.Note, AddedBy: j.AddedBy, AddedByName: j.AddedByName, CreatedAt: j.CreatedAt,
	})
}

func (s *server) deleteJavaslat(w http.ResponseWriter, r *http.Request, felhasznaloID string) {
	if err := s.app.DeleteJavaslat(r.Context(), felhasznaloID, r.PathValue("id"), r.PathValue("javaslatID")); err != nil {
		s.writeKajaError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) setSzavazat(w http.ResponseWriter, r *http.Request, felhasznaloID string) {
	var body struct {
		Backed bool `json:"backed"`
		// VendegID backs for the caller's name-only Vendeg.
		VendegID string `json:"vendegId"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	err := s.app.SetSzavazat(r.Context(), felhasznaloID, r.PathValue("id"), r.PathValue("javaslatID"),
		app.SzavazatInput{Backed: body.Backed, VendegID: body.VendegID})
	if err != nil {
		s.writeKajaError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) writeKajaError(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, app.ErrKajaLimit) {
		writeCodedError(w, http.StatusConflict, err, "kaja_limit")
		return
	}
	s.writeKiegeszitoError(w, r, err)
}
