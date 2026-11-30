package app

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"squadsync-be/internal/domain"
	"squadsync-be/internal/store"
)

// Kaja is the Kiegeszito for deciding what to eat: the Szervezo sets up
// Etkezesek ("Szombat vacsora"), Resztvevok suggest dishes (Javaslatok) for
// them and back the ones they like (Szavazas, an approval vote: any number
// of Javaslatok, each at most once), and the Szervezo picks the winner of
// each Etkezes. Szavazas is not Egyeztetes: it has nothing to do with
// Idopontok.
//
// Who may do what:
//   - Etkezesek: only the Szervezo creates, renames, reorders and deletes
//     them, in Egyeztetes and Veglegesitve (requireSetupAllowed).
//   - Javaslatok: a Resztvevo adds one (Vendegek too) once the Esemeny is
//     Veglegesitve (requireClaimAllowed). A Javaslat belongs to the
//     Felhasznalo who added it (a Tag adds their own, not one in the name
//     of a name-only Vendeg): they and the Szervezo delete it, in
//     Egyeztetes and Veglegesitve.
//   - Szavazas: a Resztvevo backs and unbacks for themselves, a Tag for
//     their name-only Vendeg, only in Veglegesitve (requireClaimAllowed).
//   - The winner: only the Szervezo picks, changes or clears it, in
//     Egyeztetes and Veglegesitve.
//
// Javaslatok are content, not claims: when someone drops out, only their
// Szavazatok are released, their Javaslatok stay.

func init() {
	registerKiegeszito(kiegeszito{
		kind:          domain.Kaja,
		releaseClaims: releaseSzavazatok,
		summary:       kajaSummary,
		notice:        kajaNotice,
	})
}

// Limits on Kaja.
const (
	MaxEtkezesNameLength    = 100
	MaxEtkezesek            = 30
	MaxJavaslatNameLength   = 100
	MaxJavaslatNoteLength   = 300
	MaxJavaslatokPerEtkezes = 50
)

// ErrKajaLimit means the Esemeny already has as many Etkezesek (or the
// Etkezes as many Javaslatok) as it can take.
var ErrKajaLimit = errors.New("too many etkezesek or javaslatok")

// JavaslatInput is a Javaslat being added. Note is optional.
type JavaslatInput struct {
	Name string
	Note string
}

// SzavazatInput backs a Javaslat (Backed true) or stops backing it. VendegID
// acts for the caller's name-only Vendeg; "" acts for the caller.
type SzavazatInput struct {
	Backed   bool
	VendegID string
}

// Kaja is an Esemeny's Kaja as one viewer sees it.
type Kaja struct {
	// Etkezesek are in the Szervezo's order.
	Etkezesek []EtkezesAllas
	// CanSetup tells whether the viewer may create, rename, reorder and
	// delete Etkezesek and pick winners now: the Szervezo.
	CanSetup bool
	// CanClaim tells whether the viewer may add and back Javaslatok now.
	CanClaim bool
}

// EtkezesAllas is an Etkezes with its Javaslatok.
type EtkezesAllas struct {
	domain.Etkezes
	// Javaslatok are sorted by Helyezes (those nobody backs last), the
	// oldest first among equals.
	Javaslatok []JavaslatAllas
	// NyertesJavaslatID is the winner's id, "" while none is picked.
	NyertesJavaslatID string
}

// JavaslatAllas is a Javaslat with its Szavazatok.
type JavaslatAllas struct {
	domain.Javaslat
	// Helyezes is its place among the Etkezes's Javaslatok: 0 while
	// nobody backs it. Ties share a place.
	Helyezes Helyezes
	// Tamogatok are the Szavazatok on it, ordered by name.
	Tamogatok []domain.Szavazat
	// Sajat tells whether the viewer backs it.
	Sajat bool
	// CanDelete tells whether the viewer may delete it now.
	CanDelete bool
}

// Kaja returns the Esemeny's Kaja. Anyone but a Tag or a Vendeg gets
// ErrNotFound; while it is switched off, ErrKiegeszitoOff.
func (a *App) Kaja(ctx context.Context, felhasznaloID, esemenyID string) (Kaja, error) {
	q := a.store.Queries
	e, err := requireKiegeszitoOn(ctx, q, esemenyID, felhasznaloID, domain.Kaja)
	if err != nil {
		return Kaja{}, err
	}
	etkezesek, err := kajaAllas(ctx, q, e.ID)
	if err != nil {
		return Kaja{}, err
	}
	out := Kaja{Etkezesek: etkezesek, CanSetup: setupAllowed(e) && e.SzervezoID == felhasznaloID}
	if out.CanClaim, err = canClaim(ctx, q, e, felhasznaloID); err != nil {
		return Kaja{}, err
	}
	for n := range out.Etkezesek {
		for m := range out.Etkezesek[n].Javaslatok {
			j := &out.Etkezesek[n].Javaslatok[m]
			j.CanDelete = setupAllowed(e) && (j.AddedBy == felhasznaloID || e.SzervezoID == felhasznaloID)
			for _, s := range j.Tamogatok {
				if s.Holder == (domain.ClaimHolder{FelhasznaloID: felhasznaloID}) {
					j.Sajat = true
				}
			}
		}
	}
	return out, nil
}

// kajaAllas reads the Esemeny's Etkezesek with their ranked Javaslatok.
func kajaAllas(ctx context.Context, q store.Queries, esemenyID string) ([]EtkezesAllas, error) {
	etkezesek, err := q.ListEtkezesek(ctx, esemenyID)
	if err != nil {
		return nil, err
	}
	javaslatok, err := q.ListJavaslatokOfEsemeny(ctx, esemenyID)
	if err != nil {
		return nil, err
	}
	szavazatok, err := q.ListSzavazatokOfEsemeny(ctx, esemenyID)
	if err != nil {
		return nil, err
	}
	out := make([]EtkezesAllas, len(etkezesek))
	index := make(map[string]int, len(etkezesek))
	for n, e := range etkezesek {
		out[n] = EtkezesAllas{Etkezes: e, Javaslatok: []JavaslatAllas{}}
		index[e.ID] = n
	}
	tamogatok := map[string][]domain.Szavazat{}
	for _, s := range szavazatok {
		tamogatok[s.JavaslatID] = append(tamogatok[s.JavaslatID], s)
	}
	for _, j := range javaslatok {
		n, ok := index[j.EtkezesID]
		if !ok {
			continue
		}
		t := tamogatok[j.ID]
		if t == nil {
			t = []domain.Szavazat{}
		}
		out[n].Javaslatok = append(out[n].Javaslatok, JavaslatAllas{Javaslat: j, Tamogatok: t})
		if j.Nyertes {
			out[n].NyertesJavaslatID = j.ID
		}
	}
	for n := range out {
		rankJavaslatok(out[n].Javaslatok)
	}
	return out, nil
}

// rankJavaslatok sets each Javaslat's Helyezes (a Javaslat nobody backs is
// passed as nil, so it gets none) and sorts them by it, the unranked last.
func rankJavaslatok(list []JavaslatAllas) {
	scores := make([]Pontszam, len(list))
	for n, j := range list {
		if len(j.Tamogatok) > 0 {
			scores[n] = Pontszam{len(j.Tamogatok)}
		}
	}
	for n, h := range Helyezesek(scores) {
		list[n].Helyezes = h
	}
	sort.SliceStable(list, func(i, j int) bool {
		a, b := list[i].Helyezes, list[j].Helyezes
		if a == 0 || b == 0 {
			return a != 0 && b == 0
		}
		return a < b
	})
}

// requireEtkezesSetup checks that the Felhasznalo may set up Etkezesek: the
// Szervezo, in a state that allows setup. It starts with
// requireKiegeszitoOn.
func requireEtkezesSetup(ctx context.Context, q store.Queries, esemenyID, felhasznaloID string) (domain.Esemeny, error) {
	e, err := requireKiegeszitoOn(ctx, q, esemenyID, felhasznaloID, domain.Kaja)
	if err != nil {
		return domain.Esemeny{}, err
	}
	if err := requireSetupAllowed(e); err != nil {
		return domain.Esemeny{}, err
	}
	if e.SzervezoID != felhasznaloID {
		return domain.Esemeny{}, ErrNotPermitted
	}
	return e, nil
}

// requireEtkezesOf returns the Etkezes if it belongs to the Esemeny.
func requireEtkezesOf(ctx context.Context, q store.Queries, e domain.Esemeny, etkezesID string) (domain.Etkezes, error) {
	et, err := q.FindEtkezes(ctx, etkezesID)
	if err != nil {
		return domain.Etkezes{}, notFound(err)
	}
	if et.EsemenyID != e.ID {
		return domain.Etkezes{}, ErrNotFound
	}
	return et, nil
}

func validEtkezesName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > MaxEtkezesNameLength {
		return "", fmt.Errorf("%w: an etkezes's name is 1 to %d characters", ErrInvalidInput, MaxEtkezesNameLength)
	}
	return name, nil
}

// AddEtkezes adds an Etkezes at the end of the Esemeny's Kaja. Only the
// Szervezo may (ErrNotPermitted for anyone else), in Egyeztetes and
// Veglegesitve (ErrSetupClosed); a bad name is ErrInvalidInput and too many
// Etkezesek ErrKajaLimit.
func (a *App) AddEtkezes(ctx context.Context, felhasznaloID, esemenyID, name string) (domain.Etkezes, error) {
	name, err := validEtkezesName(name)
	if err != nil {
		return domain.Etkezes{}, err
	}
	var et domain.Etkezes
	var after []kiegeszitoJob
	err = a.store.InTx(ctx, func(q store.Queries) error {
		e, err := requireEtkezesSetup(ctx, q, esemenyID, felhasznaloID)
		if err != nil {
			return err
		}
		existing, err := q.ListEtkezesek(ctx, e.ID)
		if err != nil {
			return err
		}
		if len(existing) >= MaxEtkezesek {
			return fmt.Errorf("%w: at most %d etkezesek", ErrKajaLimit, MaxEtkezesek)
		}
		et = domain.Etkezes{ID: randomID(), EsemenyID: e.ID, Name: name, Position: len(existing), CreatedAt: a.clock.Now()}
		if err := q.InsertEtkezes(ctx, et); err != nil {
			return err
		}
		job, err := a.ujEtkezesErtesites(ctx, q, e, felhasznaloID, et)
		if job != nil {
			after = append(after, job)
		}
		return err
	})
	if err != nil {
		return domain.Etkezes{}, err
	}
	a.kiegeszitoChanged(esemenyID, after...)
	return et, nil
}

// RenameEtkezes renames an Etkezes. The errors are those of AddEtkezes, and
// an Etkezes of another Esemeny is ErrNotFound.
func (a *App) RenameEtkezes(ctx context.Context, felhasznaloID, esemenyID, etkezesID, name string) error {
	name, err := validEtkezesName(name)
	if err != nil {
		return err
	}
	err = a.store.InTx(ctx, func(q store.Queries) error {
		e, err := requireEtkezesSetup(ctx, q, esemenyID, felhasznaloID)
		if err != nil {
			return err
		}
		et, err := requireEtkezesOf(ctx, q, e, etkezesID)
		if err != nil {
			return err
		}
		return q.RenameEtkezes(ctx, et.ID, name)
	})
	if err != nil {
		return err
	}
	a.kiegeszitoChanged(esemenyID)
	return nil
}

// MoveEtkezes moves an Etkezes one place up (direction -1) or down (1) in
// the order; at the end of the list it changes nothing. Any other direction
// is ErrInvalidInput; the other errors are those of RenameEtkezes.
func (a *App) MoveEtkezes(ctx context.Context, felhasznaloID, esemenyID, etkezesID string, direction int) error {
	if direction != -1 && direction != 1 {
		return fmt.Errorf("%w: direction is -1 or 1", ErrInvalidInput)
	}
	err := a.store.InTx(ctx, func(q store.Queries) error {
		e, err := requireEtkezesSetup(ctx, q, esemenyID, felhasznaloID)
		if err != nil {
			return err
		}
		et, err := requireEtkezesOf(ctx, q, e, etkezesID)
		if err != nil {
			return err
		}
		list, err := q.ListEtkezesek(ctx, e.ID)
		if err != nil {
			return err
		}
		from := -1
		for n, x := range list {
			if x.ID == et.ID {
				from = n
			}
		}
		to := from + direction
		if from < 0 || to < 0 || to >= len(list) {
			return nil
		}
		list[from], list[to] = list[to], list[from]
		// Rewrite every position, so they are 0, 1, 2, ... again.
		for n, x := range list {
			if err := q.SetEtkezesPosition(ctx, x.ID, n); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	a.kiegeszitoChanged(esemenyID)
	return nil
}

// DeleteEtkezes deletes an Etkezes with its Javaslatok and Szavazatok. The
// errors are those of RenameEtkezes.
func (a *App) DeleteEtkezes(ctx context.Context, felhasznaloID, esemenyID, etkezesID string) error {
	err := a.store.InTx(ctx, func(q store.Queries) error {
		e, err := requireEtkezesSetup(ctx, q, esemenyID, felhasznaloID)
		if err != nil {
			return err
		}
		et, err := requireEtkezesOf(ctx, q, e, etkezesID)
		if err != nil {
			return err
		}
		if err := q.DeleteEtkezes(ctx, et.ID); err != nil {
			return err
		}
		// Close the gap in the order.
		list, err := q.ListEtkezesek(ctx, e.ID)
		if err != nil {
			return err
		}
		for n, x := range list {
			if x.Position != n {
				if err := q.SetEtkezesPosition(ctx, x.ID, n); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	a.kiegeszitoChanged(esemenyID)
	return nil
}

// AddJavaslat adds a Javaslat to an Etkezes, as the caller. Besides the
// errors of requireKiegeszitoOn and requireClaimAllowed (only a Resztvevo,
// only in Veglegesitve), an Etkezes of another Esemeny is ErrNotFound, bad
// input ErrInvalidInput and too many Javaslatok ErrKajaLimit.
func (a *App) AddJavaslat(ctx context.Context, felhasznaloID, esemenyID, etkezesID string, in JavaslatInput) (domain.Javaslat, error) {
	in.Name, in.Note = strings.TrimSpace(in.Name), strings.TrimSpace(in.Note)
	if in.Name == "" || utf8.RuneCountInString(in.Name) > MaxJavaslatNameLength {
		return domain.Javaslat{}, fmt.Errorf("%w: a javaslat's name is 1 to %d characters", ErrInvalidInput, MaxJavaslatNameLength)
	}
	if utf8.RuneCountInString(in.Note) > MaxJavaslatNoteLength {
		return domain.Javaslat{}, fmt.Errorf("%w: a javaslat's note is at most %d characters", ErrInvalidInput, MaxJavaslatNoteLength)
	}
	var j domain.Javaslat
	err := a.store.InTx(ctx, func(q store.Queries) error {
		e, err := requireKiegeszitoOn(ctx, q, esemenyID, felhasznaloID, domain.Kaja)
		if err != nil {
			return err
		}
		et, err := requireEtkezesOf(ctx, q, e, etkezesID)
		if err != nil {
			return err
		}
		if err := requireClaimAllowed(ctx, q, e, felhasznaloID, domain.ClaimHolder{FelhasznaloID: felhasznaloID}); err != nil {
			return err
		}
		all, err := q.ListJavaslatokOfEsemeny(ctx, e.ID)
		if err != nil {
			return err
		}
		count := 0
		for _, x := range all {
			if x.EtkezesID == et.ID {
				count++
			}
		}
		if count >= MaxJavaslatokPerEtkezes {
			return fmt.Errorf("%w: at most %d javaslatok per etkezes", ErrKajaLimit, MaxJavaslatokPerEtkezes)
		}
		j = domain.Javaslat{
			ID: randomID(), EtkezesID: et.ID, EsemenyID: e.ID, Name: in.Name, Note: in.Note,
			AddedBy: felhasznaloID, CreatedAt: a.clock.Now(),
		}
		return q.InsertJavaslat(ctx, j)
	})
	if err != nil {
		return domain.Javaslat{}, err
	}
	a.kiegeszitoChanged(esemenyID)
	return j, nil
}

// requireJavaslatOf returns the Javaslat if it belongs to the Esemeny.
func requireJavaslatOf(ctx context.Context, q store.Queries, e domain.Esemeny, javaslatID string) (domain.Javaslat, error) {
	j, err := q.FindJavaslat(ctx, javaslatID)
	if err != nil {
		return domain.Javaslat{}, notFound(err)
	}
	if j.EsemenyID != e.ID {
		return domain.Javaslat{}, ErrNotFound
	}
	return j, nil
}

// DeleteJavaslat deletes a Javaslat with its Szavazatok. Only its adder
// and the Szervezo may (ErrNotPermitted for anyone else), in Egyeztetes and
// Veglegesitve (ErrSetupClosed). A Javaslat of another Esemeny is
// ErrNotFound.
func (a *App) DeleteJavaslat(ctx context.Context, felhasznaloID, esemenyID, javaslatID string) error {
	err := a.store.InTx(ctx, func(q store.Queries) error {
		e, err := requireKiegeszitoOn(ctx, q, esemenyID, felhasznaloID, domain.Kaja)
		if err != nil {
			return err
		}
		j, err := requireJavaslatOf(ctx, q, e, javaslatID)
		if err != nil {
			return err
		}
		if err := requireSetupAllowed(e); err != nil {
			return err
		}
		if j.AddedBy != felhasznaloID && e.SzervezoID != felhasznaloID {
			return ErrNotPermitted
		}
		return q.DeleteJavaslat(ctx, j.ID)
	})
	if err != nil {
		return err
	}
	a.kiegeszitoChanged(esemenyID)
	return nil
}

// SetSzavazat makes the caller (or their name-only Vendeg) back a Javaslat,
// or stop backing it. Backing it again changes nothing, so each Javaslat is
// backed at most once per person. Besides the errors of requireKiegeszitoOn
// and requireClaimAllowed, a Javaslat of another Esemeny is ErrNotFound.
func (a *App) SetSzavazat(ctx context.Context, felhasznaloID, esemenyID, javaslatID string, in SzavazatInput) error {
	holder := domain.ClaimHolder{FelhasznaloID: felhasznaloID}
	if in.VendegID != "" {
		holder = domain.ClaimHolder{VendegID: in.VendegID}
	}
	err := a.store.InTx(ctx, func(q store.Queries) error {
		e, err := requireKiegeszitoOn(ctx, q, esemenyID, felhasznaloID, domain.Kaja)
		if err != nil {
			return err
		}
		j, err := requireJavaslatOf(ctx, q, e, javaslatID)
		if err != nil {
			return err
		}
		if err := requireClaimAllowed(ctx, q, e, felhasznaloID, holder); err != nil {
			return err
		}
		return q.SetSzavazat(ctx, j.ID, holder, in.Backed, a.clock.Now())
	})
	if err != nil {
		return err
	}
	a.kiegeszitoChanged(esemenyID)
	return nil
}

// SetNyertes picks the winning Javaslat of an Etkezes, replacing the earlier
// one; an empty javaslatID clears it. Only the Szervezo may (ErrNotPermitted
// for anyone else), in Egyeztetes and Veglegesitve. A Javaslat that isn't
// the Etkezes's is ErrNotFound.
func (a *App) SetNyertes(ctx context.Context, felhasznaloID, esemenyID, etkezesID, javaslatID string) error {
	err := a.store.InTx(ctx, func(q store.Queries) error {
		e, err := requireEtkezesSetup(ctx, q, esemenyID, felhasznaloID)
		if err != nil {
			return err
		}
		et, err := requireEtkezesOf(ctx, q, e, etkezesID)
		if err != nil {
			return err
		}
		if javaslatID != "" {
			j, err := requireJavaslatOf(ctx, q, e, javaslatID)
			if err != nil {
				return err
			}
			if j.EtkezesID != et.ID {
				return ErrNotFound
			}
		}
		return q.SetNyertes(ctx, et.ID, javaslatID)
	})
	if err != nil {
		return err
	}
	a.kiegeszitoChanged(esemenyID)
	return nil
}

// releaseSzavazatok is Kaja's claim releaser: it removes the matching
// Szavazatok (their Javaslatok stay) and reports how many it freed.
func releaseSzavazatok(ctx context.Context, t *kiegeszitoTx, release func(domain.ClaimHolder) bool) ([]string, error) {
	szavazatok, err := t.q.ListSzavazatokOfEsemeny(ctx, t.e.ID)
	if err != nil {
		return nil, err
	}
	freed := 0
	for _, s := range szavazatok {
		if !release(s.Holder) {
			continue
		}
		if err := t.q.SetSzavazat(ctx, s.JavaslatID, s.Holder, false, t.a.clock.Now()); err != nil {
			return nil, err
		}
		freed++
	}
	if freed == 0 {
		return nil, nil
	}
	return []string{fmt.Sprintf("%d kaja-szavazat", freed)}, nil
}

// kajaSummary is Kaja's fragment of the Discord summary line.
func kajaSummary(ctx context.Context, t *kiegeszitoTx) (string, error) {
	etkezesek, err := kajaAllas(ctx, t.q, t.e.ID)
	if err != nil {
		return "", err
	}
	if len(etkezesek) == 0 {
		return "", nil
	}
	eldontve := 0
	for _, et := range etkezesek {
		if et.NyertesJavaslatID != "" {
			eldontve++
		}
	}
	return fmt.Sprintf("🍽 %d étkezés, %d eldöntve", len(etkezesek), eldontve), nil
}
