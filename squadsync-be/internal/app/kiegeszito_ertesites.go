package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"squadsync-be/internal/domain"
	"squadsync-be/internal/gateway"
	"squadsync-be/internal/store"
)

// Kiegeszito notifications (gateway.KiegeszitoErtesites) tell the
// Resztvevok that a Kiegeszito needs them to decide something. Claiming is
// open only while the Esemeny is Veglegesitve, so nothing is sent before:
//
//   - Confirming the Esemeny (ConfirmIdopont) sends one "döntésre vár"
//     notification with every enabled Kiegeszito's notice hook: Autok
//     still needed (with the answer buttons), open food Szavazasok, missing
//     Tetelek, Resztvevok without an Agy. Nothing is sent when no hook has
//     anything to say.
//   - While Veglegesitve, setting a bigger need of Autok (SetAutoigeny)
//     asks for Autok again, a new Etkezes (AddEtkezes) announces its
//     Szavazas, and new Tetelek (AddTetel) are batched: the first one
//     schedules a job felszerelesErtesitesDelay later, which lists every
//     Tetel added since.
//
// With a Csatorna the notification is posted there, and Vendegek who are
// Felhasznalok also get it by DM (they may not be on the server). Without
// one, every Resztvevo who is a Felhasznalo gets it by DM. Whoever caused
// it never gets a DM about it.

// kiegeszitoNotice is one Kiegeszito's point in the "döntésre vár"
// notification.
type kiegeszitoNotice struct {
	// Line is the point, "" for nothing to decide.
	Line string
	// AutoValasz asks for the Autoigeny answer buttons.
	AutoValasz bool
}

// Headlines of the Kiegeszito notifications.
const (
	dontesreVarHeadline   = "📋 Döntésre vár"
	autokKellenekHeadline = "🚗 Autók kellenek"
	ujSzavazasHeadline    = "🍽 Új szavazás a kajáról"
	ujTetelekHeadline     = "🎒 Új tételek a felszereléslistán"
)

// felszerelesErtesitesDelay is how long new Tetelek are batched before
// they are announced, so a Szervezo adding ten in a row sends one message.
const felszerelesErtesitesDelay = 10 * time.Minute

// maxErtesitesLines bounds the points of one notification.
const maxErtesitesLines = 15

// jobFelszerelesErtesites announces the Tetelek added since its payload's
// Since (runFelszerelesErtesites).
const jobFelszerelesErtesites jobKind = "felszereles_ertesites"

type felszerelesErtesitesPayload struct {
	Since time.Time `json:"since"`
}

// kiegeszitoErtesites builds a notification about the Esemeny.
func (a *App) kiegeszitoErtesites(ctx context.Context, q store.Queries, e domain.Esemeny, headline string, lines []string, autoValasz bool) (gateway.KiegeszitoErtesites, error) {
	csoport, err := q.FindCsoport(ctx, e.CsoportID)
	if err != nil {
		return gateway.KiegeszitoErtesites{}, err
	}
	if len(lines) > maxErtesitesLines {
		more := len(lines) - maxErtesitesLines + 1
		lines = append(lines[:maxErtesitesLines-1:maxErtesitesLines-1], fmt.Sprintf("… és még %d", more))
	}
	return gateway.KiegeszitoErtesites{
		EsemenyID:   e.ID,
		Headline:    headline,
		CsoportName: csoport.Name,
		Title:       e.Title,
		Lines:       lines,
		AutoValasz:  autoValasz,
		Link:        a.esemenyURL(e.ID),
	}, nil
}

// sendKiegeszitoErtesites delivers a notification (see the top of this
// file). skipID is the Felhasznalo who caused it, "" for none.
func (a *App) sendKiegeszitoErtesites(ctx context.Context, e domain.Esemeny, skipID string, n gateway.KiegeszitoErtesites) {
	q := a.store.Queries
	vs, err := q.ListVisszajelzesekOfEsemeny(ctx, e.ID)
	if err != nil {
		a.log.Error("send kiegeszito ertesites", "esemeny", e.ID, "err", err)
		return
	}
	resztvevok := resztvevokOf(e, vs)
	csatorna, err := q.FindCsatorna(ctx, e.CsoportID)
	inCsatorna := err == nil
	switch {
	case inCsatorna:
		cctx, cancel := context.WithTimeout(ctx, discordCallTimeout)
		err := a.discord.PostKiegeszitoErtesites(cctx, csatorna.ChannelID, n)
		cancel()
		a.logDiscordError("post kiegeszito ertesites", err, "esemeny", e.ID, "channel_id", csatorna.ChannelID)
	case !errors.Is(err, store.ErrNotFound):
		a.log.Error("send kiegeszito ertesites", "esemeny", e.ID, "err", err)
		return
	}
	for _, r := range resztvevok {
		if r.VendegID != "" || r.FelhasznaloID == "" || r.FelhasznaloID == skipID {
			continue // a name-only Vendeg has no Discord
		}
		if inCsatorna && !r.IsVendeg {
			continue // a Tag sees the Csatorna
		}
		for _, discordID := range a.dmAccounts(ctx, e.CsoportID, r.FelhasznaloID) {
			cctx, cancel := context.WithTimeout(ctx, discordCallTimeout)
			err := a.discord.SendKiegeszitoErtesitesDM(cctx, discordID, n)
			cancel()
			a.logDiscordError("send kiegeszito ertesites dm", err, "felhasznalo", r.FelhasznaloID, "discord_id", discordID, "esemeny", e.ID)
		}
	}
}

// sendDontesreVar sends the "döntésre vár" notification of a newly
// confirmed Esemeny, if any enabled Kiegeszito has something to decide. It
// runs after the commit, reading the current state.
func (a *App) sendDontesreVar(ctx context.Context, esemenyID, actorID string) {
	q := a.store.Queries
	e, err := q.FindEsemeny(ctx, esemenyID)
	if err != nil {
		a.log.Error("send dontesre var", "esemeny", esemenyID, "err", err)
		return
	}
	if e.Allapot != domain.Veglegesitve {
		return
	}
	enabled, err := q.EnabledKiegeszitok(ctx, e.ID)
	if err != nil {
		a.log.Error("send dontesre var", "esemeny", esemenyID, "err", err)
		return
	}
	t := &kiegeszitoTx{a: a, q: q, e: e, enabled: true}
	var lines []string
	autoValasz := false
	for _, k := range a.registered() {
		if !enabled[k.kind] || k.notice == nil {
			continue
		}
		n, err := k.notice(ctx, t)
		if err != nil {
			a.log.Error("send dontesre var", "esemeny", esemenyID, "kiegeszito", k.kind, "err", err)
			return
		}
		if n.Line != "" {
			lines = append(lines, n.Line)
			autoValasz = autoValasz || n.AutoValasz
		}
	}
	if len(lines) == 0 {
		return
	}
	n, err := a.kiegeszitoErtesites(ctx, q, e, dontesreVarHeadline, lines, autoValasz)
	if err != nil {
		a.log.Error("send dontesre var", "esemeny", esemenyID, "err", err)
		return
	}
	a.sendKiegeszitoErtesites(ctx, e, actorID, n)
}

// ujEtkezesErtesites queues, for a new Etkezes of a Veglegesitve Esemeny,
// the notification of its Szavazas. Call it in the use case's transaction.
func (a *App) ujEtkezesErtesites(ctx context.Context, q store.Queries, e domain.Esemeny, actorID string, et domain.Etkezes) (kiegeszitoJob, error) {
	if e.Allapot != domain.Veglegesitve {
		return nil, nil
	}
	line := fmt.Sprintf("%s: javasolj ételt, és szavazz, mit egyetek!", et.Name)
	n, err := a.kiegeszitoErtesites(ctx, q, e, ujSzavazasHeadline, []string{line}, false)
	if err != nil {
		return nil, err
	}
	return func(ctx context.Context, a *App) { a.sendKiegeszitoErtesites(ctx, e, actorID, n) }, nil
}

// scheduleFelszerelesErtesites starts a batch of new Tetelek, unless one is
// already waiting. Call it in the transaction that adds a Tetel.
func (a *App) scheduleFelszerelesErtesites(ctx context.Context, q store.Queries, e domain.Esemeny, addedAt time.Time) error {
	if e.Allapot != domain.Veglegesitve {
		return nil
	}
	pending, err := q.HasPendingJob(ctx, string(jobFelszerelesErtesites), e.ID)
	if err != nil || pending {
		return err
	}
	return a.scheduleJob(ctx, q, jobFelszerelesErtesites, e.ID, addedAt.Add(felszerelesErtesitesDelay),
		felszerelesErtesitesPayload{Since: addedAt})
}

// runFelszerelesErtesites announces the Tetelek added since the batch
// started, if the Esemeny is still Veglegesitve with Felszereles on and
// any of them is left. Whoever added them all gets no DM about them.
func (a *App) runFelszerelesErtesites(ctx context.Context, q store.Queries, j store.Job) (func(context.Context), error) {
	var p felszerelesErtesitesPayload
	if err := jobPayload(j, &p); err != nil {
		return nil, err
	}
	e, err := q.FindEsemeny(ctx, j.EsemenyID)
	if err != nil {
		return nil, err
	}
	if e.Allapot != domain.Veglegesitve {
		return nil, nil
	}
	enabled, err := q.EnabledKiegeszitok(ctx, e.ID)
	if err != nil || !enabled[domain.Felszereles] {
		return nil, err
	}
	tetelek, err := felszerelesAllas(ctx, q, e.ID)
	if err != nil {
		return nil, err
	}
	var lines []string
	adders := map[string]bool{}
	for _, t := range tetelek {
		if t.CreatedAt.Before(p.Since) {
			continue
		}
		adders[t.AddedBy] = true
		switch {
		case t.MindenkiHozza:
			lines = append(lines, fmt.Sprintf("%s (mindenki hozza)", t.Name))
		case t.Hianyzik > 0:
			lines = append(lines, fmt.Sprintf("%s: még %d db kell", t.Name, t.Hianyzik))
		default:
			lines = append(lines, fmt.Sprintf("%s: megvan", t.Name))
		}
	}
	if len(lines) == 0 {
		return nil, nil
	}
	skipID := ""
	if len(adders) == 1 {
		for id := range adders {
			skipID = id
		}
	}
	n, err := a.kiegeszitoErtesites(ctx, q, e, ujTetelekHeadline, lines, false)
	if err != nil {
		return nil, err
	}
	return func(ctx context.Context) { a.sendKiegeszitoErtesites(ctx, e, skipID, n) }, nil
}

// kajaNotice lists the Etkezesek whose winner isn't picked yet.
func kajaNotice(ctx context.Context, t *kiegeszitoTx) (kiegeszitoNotice, error) {
	etkezesek, err := kajaAllas(ctx, t.q, t.e.ID)
	if err != nil {
		return kiegeszitoNotice{}, err
	}
	var open []string
	for _, et := range etkezesek {
		if et.NyertesJavaslatID == "" {
			open = append(open, et.Name)
		}
	}
	if len(open) == 0 {
		return kiegeszitoNotice{}, nil
	}
	return kiegeszitoNotice{Line: "🍽 Kaja: javasolj és szavazz – " + strings.Join(open, ", ")}, nil
}

// felszerelesNotice tells how many things are still missing.
func felszerelesNotice(ctx context.Context, t *kiegeszitoTx) (kiegeszitoNotice, error) {
	tetelek, err := felszerelesAllas(ctx, t.q, t.e.ID)
	if err != nil {
		return kiegeszitoNotice{}, err
	}
	hianyzik := 0
	for _, allas := range tetelek {
		hianyzik += allas.Hianyzik
	}
	if hianyzik == 0 {
		return kiegeszitoNotice{}, nil
	}
	return kiegeszitoNotice{Line: fmt.Sprintf("🎒 Felszerelés: %d db hiányzik még – vállald, amit hozol", hianyzik)}, nil
}

// szallasNotice tells how many Resztvevok have no Agy yet, once there are
// Szobak.
func szallasNotice(ctx context.Context, t *kiegeszitoTx) (kiegeszitoNotice, error) {
	d, err := readSzallas(ctx, t.q, t.e.ID)
	if err != nil {
		return kiegeszitoNotice{}, err
	}
	if len(d.szobak) == 0 {
		return kiegeszitoNotice{}, nil
	}
	resztvevok, err := t.Resztvevok(ctx)
	if err != nil {
		return kiegeszitoNotice{}, err
	}
	n := len(d.agyNelkul(resztvevok))
	if n == 0 {
		return kiegeszitoNotice{}, nil
	}
	return kiegeszitoNotice{Line: fmt.Sprintf("🛏 Szállás: %d főnek nincs még ágya – foglalj helyet", n)}, nil
}
