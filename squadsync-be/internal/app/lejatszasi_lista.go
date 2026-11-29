package app

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"squadsync-be/internal/domain"
	"squadsync-be/internal/gateway"
	"squadsync-be/internal/store"
)

// Lejatszasi lista (#23, ADR-0006) is the Kiegeszito that gives an Esemeny
// a shared Spotify playlist on the one owner account. Resztvevok add Dalok
// to it by pasting a Spotify track link, on the web or with /zene.
//
// # The playlist
//
// Switching it on (switchedOn, also on a copied Esemeny) asks for the
// playlist (ensurePlaylist): unless one is stored or a creation job is
// pending, it schedules a durable lejatszasi_lista_letrehozas job, which
// creates a public playlist named after the Esemeny and stores its id and
// link. Switching it on again, or off, never makes a second one, and the
// playlist is never deleted, not even when the Esemeny is Elmaradt.
//
// # Dalok
//
//   - Adding (AddDal): a Resztvevo, for themselves, while the Esemeny is
//     Veglegesitve or Lezajlott. A track is on the list at most once. The
//     Dal row is stored and, once the playlist exists, a durable
//     dal_hozzaadas job adds it on Spotify. A Dal added while the playlist
//     is still being created waits: the creation job's finish schedules a
//     dal_hozzaadas for every Dal not yet on Spotify.
//   - Removing (RemoveDal): its adder or the Szervezo, in the same states.
//     The row goes at once; a durable dal_torles job removes the track
//     from the playlist. If the track was added again meanwhile, the
//     removal took the new Dal's copy off too, so its finish adds it again.
//   - Retrying: ensurePlaylist (each AddDal and each switch-on) schedules a
//     dal_hozzaadas for every Dal not yet on Spotify that has none pending,
//     so a Dal whose job gave up is retried then. Each dal_hozzaadas has
//     its own kerelem, so a new one is never taken for a done one.
//   - Adding is at least once: if the process dies after Spotify added the
//     track but before the job was marked done, the job runs again and the
//     track is on the playlist twice. Removing the Dal removes both.
//   - Dalok are content, not claims: a drop-out keeps them, so there is no
//     releaseClaims.
//
// # Without Spotify
//
// Without the Spotify credentials (gateway.Disabled), the Kiegeszito can
// still be switched on and shows that Spotify isn't set up; no job is
// scheduled and adding a Dal is refused (ErrSpotifyNotConfigured).

func init() {
	registerKiegeszito(kiegeszito{
		kind:       domain.LejatszasiLista,
		switchedOn: lejatszasiListaSwitchedOn,
		summary:    lejatszasiListaSummary,
	})
}

// The durable job kinds of Lejatszasi lista.
const (
	// jobLejatszasiListaLetrehozas creates the Esemeny's playlist.
	jobLejatszasiListaLetrehozas jobKind = "lejatszasi_lista_letrehozas"
	// jobDalHozzaadas adds one Dal to the playlist.
	jobDalHozzaadas jobKind = "dal_hozzaadas"
	// jobDalTorles removes a removed Dal's track from the playlist.
	jobDalTorles jobKind = "dal_torles"
)

const (
	// MaxDalok bounds an Esemeny's Lejatszasi lista.
	MaxDalok = 500
	// spotifyCallTimeout bounds one call to Spotify from a job.
	spotifyCallTimeout = 30 * time.Second
	// spotifyLookupTimeout bounds reading a track while a Dal is added, so
	// the web and the bot stay quick.
	spotifyLookupTimeout = 5 * time.Second
	// playlistSuffix ends every playlist's name.
	playlistSuffix = " – Squad Sync"
	// maxPlaylistTitle bounds the Esemeny's title in the playlist's name.
	maxPlaylistTitle = 80
)

// Errors of Lejatszasi lista.
var (
	// ErrSpotifyNotConfigured means the server has no Spotify credentials.
	ErrSpotifyNotConfigured = errors.New("spotify is not configured")
	// ErrDalLink means the link isn't a Spotify track link or URI.
	ErrDalLink = fmt.Errorf("%w: not a spotify track link", ErrInvalidInput)
	// ErrDalNotFound means Spotify has no track of the link.
	ErrDalNotFound = errors.New("spotify has no such track")
	// ErrDalDuplicate means the track is already on the list.
	ErrDalDuplicate = errors.New("the track is already on the lejatszasi lista")
	// ErrDalClosed means Dalok can be added or removed only while the
	// Esemeny is Veglegesitve or Lezajlott.
	ErrDalClosed = errors.New("dalok can be changed only while the esemeny is veglegesitve or lezajlott")
	// ErrTooManyDalok means the list has MaxDalok Dalok.
	ErrTooManyDalok = fmt.Errorf("%w: at most %d dalok", ErrInvalidInput, MaxDalok)
)

// LejatszasiLista is an Esemeny's Lejatszasi lista as one viewer sees it.
type LejatszasiLista struct {
	// Configured tells whether the server can reach Spotify.
	Configured bool
	// Playlist is the Spotify playlist, nil while it is being created (or
	// Spotify isn't set up).
	Playlist *domain.LejatszasiListaPlaylist
	// Dalok are oldest first.
	Dalok []DalAllas
	// CanAdd tells whether the viewer may add a Dal now.
	CanAdd bool
}

// DalAllas is one Dal with what the viewer may do with it.
type DalAllas struct {
	domain.Dal
	// CanRemove tells whether the viewer may remove it now.
	CanRemove bool
}

// LejatszasiListaEsemeny is an Esemeny the Felhasznalo may add a Dal to.
type LejatszasiListaEsemeny struct {
	ID          string
	Title       string
	CsoportName string
}

// spotifyConfigured tells whether the server has the Spotify credentials.
func (a *App) spotifyConfigured() bool {
	if _, disabled := a.spotify.(gateway.Disabled); disabled || a.spotify == nil {
		return false
	}
	return true
}

// dalokOpen tells whether Dalok can be added or removed in the Esemeny's
// state.
func dalokOpen(e domain.Esemeny) bool {
	return e.Allapot == domain.Veglegesitve || e.Allapot == domain.Lezajlott
}

// trackIDPattern is a Spotify track id: 22 base62 characters.
var trackIDPattern = regexp.MustCompile(`^[0-9A-Za-z]{22}$`)

// ParseSpotifyTrack reads the track id out of a Spotify track link
// (https://open.spotify.com/track/<id>?si=…, also with an intl-xx segment)
// or URI (spotify:track:<id>). Anything else is ErrDalLink.
func ParseSpotifyTrack(link string) (string, error) {
	s := strings.Trim(strings.TrimSpace(link), "<>")
	var id string
	if rest, ok := strings.CutPrefix(s, "spotify:track:"); ok {
		id = rest
	} else {
		if !strings.Contains(s, "://") {
			s = "https://" + s
		}
		// spotify.link short links need a request to resolve, so they are
		// refused: the share menu's "Copy link" gives an open.spotify.com one.
		u, err := url.Parse(s)
		if err != nil {
			return "", ErrDalLink
		}
		host := strings.ToLower(u.Hostname())
		if (u.Scheme != "https" && u.Scheme != "http") || (host != "open.spotify.com" && host != "play.spotify.com") {
			return "", ErrDalLink
		}
		parts := strings.Split(strings.Trim(u.Path, "/"), "/")
		if len(parts) > 0 && (strings.HasPrefix(parts[0], "intl-") || parts[0] == "embed") {
			parts = parts[1:]
		}
		if len(parts) != 2 || parts[0] != "track" {
			return "", ErrDalLink
		}
		id = parts[1]
	}
	if !trackIDPattern.MatchString(id) {
		return "", ErrDalLink
	}
	return id, nil
}

// LejatszasiLista returns the Esemeny's Lejatszasi lista. Anyone but a Tag
// or a Vendeg gets ErrNotFound; while it is switched off, ErrKiegeszitoOff.
func (a *App) LejatszasiLista(ctx context.Context, felhasznaloID, esemenyID string) (LejatszasiLista, error) {
	q := a.store.Queries
	e, err := requireKiegeszitoOn(ctx, q, esemenyID, felhasznaloID, domain.LejatszasiLista)
	if err != nil {
		return LejatszasiLista{}, err
	}
	out := LejatszasiLista{Configured: a.spotifyConfigured(), Dalok: []DalAllas{}}
	p, err := q.FindLejatszasiListaPlaylist(ctx, e.ID)
	switch {
	case err == nil:
		out.Playlist = &p
	case !errors.Is(err, store.ErrNotFound):
		return LejatszasiLista{}, err
	}
	dalok, err := q.ListDalok(ctx, e.ID)
	if err != nil {
		return LejatszasiLista{}, err
	}
	for _, d := range dalok {
		out.Dalok = append(out.Dalok, DalAllas{
			Dal:       d,
			CanRemove: dalokOpen(e) && (d.AddedBy == felhasznaloID || e.SzervezoID == felhasznaloID),
		})
	}
	if out.Configured && dalokOpen(e) {
		if out.CanAdd, err = isResztvevo(ctx, q, e, domain.ClaimHolder{FelhasznaloID: felhasznaloID}); err != nil {
			return LejatszasiLista{}, err
		}
	}
	return out, nil
}

// LejatszasiListaEsemenyek lists the Esemenyek the Felhasznalo may add a
// Dal to now: those with Lejatszasi lista on, Veglegesitve or Lezajlott,
// that they are a Resztvevo of. Newest first.
func (a *App) LejatszasiListaEsemenyek(ctx context.Context, felhasznaloID string) ([]LejatszasiListaEsemeny, error) {
	q := a.store.Queries
	list, err := q.ListLejatszasiListaEsemenyek(ctx, felhasznaloID)
	if err != nil {
		return nil, err
	}
	out := []LejatszasiListaEsemeny{}
	for _, item := range list {
		ok, err := isResztvevo(ctx, q, item.Esemeny, domain.ClaimHolder{FelhasznaloID: felhasznaloID})
		if err != nil {
			return nil, err
		}
		if ok {
			out = append(out, LejatszasiListaEsemeny{ID: item.Esemeny.ID, Title: item.Esemeny.Title, CsoportName: item.CsoportName})
		}
	}
	return out, nil
}

// requireDalAdd checks that the Felhasznalo may add the track to the
// Esemeny's list now, and returns the Esemeny.
func requireDalAdd(ctx context.Context, q store.Queries, esemenyID, felhasznaloID, trackID string) (domain.Esemeny, error) {
	e, err := requireKiegeszitoOn(ctx, q, esemenyID, felhasznaloID, domain.LejatszasiLista)
	if err != nil {
		return domain.Esemeny{}, err
	}
	if !dalokOpen(e) {
		return domain.Esemeny{}, ErrDalClosed
	}
	ok, err := isResztvevo(ctx, q, e, domain.ClaimHolder{FelhasznaloID: felhasznaloID})
	if err != nil {
		return domain.Esemeny{}, err
	}
	if !ok {
		return domain.Esemeny{}, ErrNotResztvevo
	}
	if _, err := q.FindDalByTrack(ctx, e.ID, trackID); err == nil {
		return domain.Esemeny{}, ErrDalDuplicate
	} else if !errors.Is(err, store.ErrNotFound) {
		return domain.Esemeny{}, err
	}
	dalok, err := q.ListDalok(ctx, e.ID)
	if err != nil {
		return domain.Esemeny{}, err
	}
	if len(dalok) >= MaxDalok {
		return domain.Esemeny{}, ErrTooManyDalok
	}
	return e, nil
}

// AddDal adds the track of a Spotify link to the Esemeny's Lejatszasi
// lista, for the caller, and schedules adding it on Spotify. It reads the
// track's name from Spotify first; if Spotify can't answer in time, the Dal
// is added anyway and the job fills the name in.
//
// Besides the errors of requireKiegeszitoOn: a bad link is ErrDalLink, a
// track Spotify doesn't know ErrDalNotFound, one already on the list
// ErrDalDuplicate, the wrong state ErrDalClosed, a caller who isn't a
// Resztvevo ErrNotResztvevo, and a server without Spotify
// ErrSpotifyNotConfigured.
func (a *App) AddDal(ctx context.Context, felhasznaloID, esemenyID, link string) (domain.Dal, error) {
	trackID, err := ParseSpotifyTrack(link)
	if err != nil {
		return domain.Dal{}, err
	}
	// Refuse what can be refused before asking Spotify.
	if _, err := requireDalAdd(ctx, a.store.Queries, esemenyID, felhasznaloID, trackID); err != nil {
		return domain.Dal{}, err
	}
	if !a.spotifyConfigured() {
		return domain.Dal{}, ErrSpotifyNotConfigured
	}
	d := domain.Dal{ID: randomID(), TrackID: trackID, AddedBy: felhasznaloID}
	cctx, cancel := context.WithTimeout(ctx, spotifyLookupTimeout)
	track, err := a.spotify.GetTrack(cctx, trackID)
	cancel()
	switch {
	case errors.Is(err, gateway.ErrSpotifyTrackNotFound):
		return domain.Dal{}, ErrDalNotFound
	case err != nil:
		a.log.Warn("read spotify track; adding the dal without its name", "track", trackID, "err", err)
	default:
		d.Cim, d.Eloadok = track.Name, strings.Join(track.Artists, ", ")
	}

	err = a.store.InTx(ctx, func(q store.Queries) error {
		e, err := requireDalAdd(ctx, q, esemenyID, felhasznaloID, trackID)
		if err != nil {
			return err
		}
		d.EsemenyID, d.CreatedAt = e.ID, a.clock.Now()
		if err := q.InsertDal(ctx, d); errors.Is(err, store.ErrDalDuplicate) {
			return ErrDalDuplicate
		} else if err != nil {
			return err
		}
		// Schedules adding it (and any Dal whose adding gave up), or
		// creating the playlist, whose finish adds it.
		if err := a.ensurePlaylist(ctx, q, e.ID); err != nil {
			return err
		}
		d, err = q.FindDal(ctx, d.ID)
		return err
	})
	if err != nil {
		return domain.Dal{}, err
	}
	a.kiegeszitoChanged(esemenyID)
	return d, nil
}

// RemoveDal removes a Dal from the Esemeny's Lejatszasi lista and schedules
// removing it on Spotify. Only its adder or the Szervezo may
// (ErrNotPermitted), while the Esemeny is Veglegesitve or Lezajlott
// (ErrDalClosed). A Dal of another Esemeny is ErrNotFound; plus the errors
// of requireKiegeszitoOn.
func (a *App) RemoveDal(ctx context.Context, felhasznaloID, esemenyID, dalID string) error {
	err := a.store.InTx(ctx, func(q store.Queries) error {
		e, err := requireKiegeszitoOn(ctx, q, esemenyID, felhasznaloID, domain.LejatszasiLista)
		if err != nil {
			return err
		}
		d, err := q.FindDal(ctx, dalID)
		if err != nil {
			return notFound(err)
		}
		if d.EsemenyID != e.ID {
			return ErrNotFound
		}
		if !dalokOpen(e) {
			return ErrDalClosed
		}
		if d.AddedBy != felhasznaloID && e.SzervezoID != felhasznaloID {
			return ErrNotPermitted
		}
		if err := q.DeleteDal(ctx, d.ID); err != nil {
			return err
		}
		// One not yet on Spotify: its dal_hozzaadas finds it gone, or, if
		// it is adding it right now, schedules the removal itself.
		if d.FelkerultAt == nil {
			return nil
		}
		return a.scheduleDalTorles(ctx, q, e.ID, d.TrackID)
	})
	if err != nil {
		return err
	}
	a.kiegeszitoChanged(esemenyID)
	return nil
}

// lejatszasiListaSwitchedOn asks for the playlist each time the Kiegeszito
// is switched on (see ensurePlaylist).
func lejatszasiListaSwitchedOn(ctx context.Context, t *kiegeszitoTx) error {
	return t.a.ensurePlaylist(ctx, t.q, t.e.ID)
}

// ensurePlaylist schedules creating the Esemeny's playlist, in the caller's
// transaction, unless Spotify isn't set up, the Esemeny has one, or its
// creation is pending. Once it has one, it schedules adding every Dal not
// yet on Spotify that has no dal_hozzaadas pending (one whose job gave up).
// It is idempotent.
func (a *App) ensurePlaylist(ctx context.Context, q store.Queries, esemenyID string) error {
	if !a.spotifyConfigured() {
		return nil
	}
	if _, err := q.FindLejatszasiListaPlaylist(ctx, esemenyID); err == nil {
		return a.scheduleWaitingDalok(ctx, q, esemenyID)
	} else if !errors.Is(err, store.ErrNotFound) {
		return err
	}
	pending, err := q.HasPendingJob(ctx, string(jobLejatszasiListaLetrehozas), esemenyID)
	if err != nil || pending {
		return err
	}
	// A fresh kerelem: an earlier creation job that gave up stays done.
	return a.scheduleJob(ctx, q, jobLejatszasiListaLetrehozas, esemenyID, a.clock.Now(), kerelemPayload{Kerelem: randomID()})
}

// kerelemPayload makes each job of a kind distinct.
type kerelemPayload struct {
	Kerelem string `json:"kerelem"`
}

// dalHozzaadasPayload identifies a dal_hozzaadas job: the Dal, and a
// kerelem that makes each job distinct, so a retry is never taken for an
// earlier job that is done.
type dalHozzaadasPayload struct {
	Dal     string `json:"dal"`
	Kerelem string `json:"kerelem"`
}

// dalTorlesPayload identifies a dal_torles job.
type dalTorlesPayload struct {
	Track   string `json:"track"`
	Kerelem string `json:"kerelem"`
}

// scheduleDalHozzaadas schedules adding the Dal on Spotify, unless a job
// for it is pending.
func (a *App) scheduleDalHozzaadas(ctx context.Context, q store.Queries, d domain.Dal) error {
	pending, err := q.HasPendingJobFor(ctx, string(jobDalHozzaadas), d.EsemenyID, "dal", d.ID)
	if err != nil || pending {
		return err
	}
	return a.scheduleJob(ctx, q, jobDalHozzaadas, d.EsemenyID, a.clock.Now(), dalHozzaadasPayload{Dal: d.ID, Kerelem: randomID()})
}

// scheduleWaitingDalok schedules adding every Dal of the Esemeny that isn't
// on Spotify yet.
func (a *App) scheduleWaitingDalok(ctx context.Context, q store.Queries, esemenyID string) error {
	dalok, err := q.ListDalok(ctx, esemenyID)
	if err != nil {
		return err
	}
	for _, d := range dalok {
		if d.FelkerultAt != nil {
			continue
		}
		if err := a.scheduleDalHozzaadas(ctx, q, d); err != nil {
			return err
		}
	}
	return nil
}

func (a *App) scheduleDalTorles(ctx context.Context, q store.Queries, esemenyID, trackID string) error {
	return a.scheduleJob(ctx, q, jobDalTorles, esemenyID, a.clock.Now(), dalTorlesPayload{Track: trackID, Kerelem: randomID()})
}

// playlistName is the name of the Esemeny's playlist.
func playlistName(title string) string {
	title = strings.TrimSpace(title)
	if utf8.RuneCountInString(title) > maxPlaylistTitle {
		title = string([]rune(title)[:maxPlaylistTitle-1]) + "…"
	}
	return title + playlistSuffix
}

// runLejatszasiListaLetrehozas creates the Esemeny's playlist, unless it
// has one or the Kiegeszito was switched off meanwhile (switching it on
// again asks again). Its finish stores the playlist and schedules adding
// every Dal that waited for it.
func (a *App) runLejatszasiListaLetrehozas(ctx context.Context, q store.Queries, j store.Job) (durableCall, error) {
	if !a.spotifyConfigured() {
		return nil, nil
	}
	if _, err := q.FindLejatszasiListaPlaylist(ctx, j.EsemenyID); err == nil {
		return nil, nil
	} else if !errors.Is(err, store.ErrNotFound) {
		return nil, err
	}
	e, err := q.FindEsemeny(ctx, j.EsemenyID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	on, err := q.EnabledKiegeszitok(ctx, e.ID)
	if err != nil || !on[domain.LejatszasiLista] {
		return nil, err
	}
	name := playlistName(e.Title)
	return func(ctx context.Context) (func(context.Context, store.Queries) error, error) {
		cctx, cancel := context.WithTimeout(ctx, spotifyCallTimeout)
		p, err := a.spotify.CreatePlaylist(cctx, name)
		cancel()
		if err != nil {
			return nil, fmt.Errorf("create spotify playlist: %w", err)
		}
		return func(ctx context.Context, q store.Queries) error {
			stored, err := q.InsertLejatszasiListaPlaylist(ctx, domain.LejatszasiListaPlaylist{
				EsemenyID: e.ID, PlaylistID: p.ID, URL: p.URL, CreatedAt: a.clock.Now(),
			})
			if err != nil {
				return err
			}
			if !stored {
				a.log.Warn("spotify playlist created twice; keeping the first", "esemeny", e.ID, "playlist", p.ID)
				return nil
			}
			return a.scheduleWaitingDalok(ctx, q, e.ID)
		}, nil
	}, nil
}

// runDalHozzaadas adds one Dal to the playlist, unless it is gone, already
// there, or the playlist doesn't exist yet (its creation adds it then).
func (a *App) runDalHozzaadas(ctx context.Context, q store.Queries, j store.Job) (durableCall, error) {
	var payload dalHozzaadasPayload
	if err := jobPayload(j, &payload); err != nil {
		return nil, err
	}
	if !a.spotifyConfigured() {
		return nil, nil
	}
	d, err := q.FindDal(ctx, payload.Dal)
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	}
	if err != nil || d.FelkerultAt != nil {
		return nil, err
	}
	p, err := q.FindLejatszasiListaPlaylist(ctx, d.EsemenyID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return func(ctx context.Context) (func(context.Context, store.Queries) error, error) {
		var track *gateway.SpotifyTrack
		if d.Cim == "" {
			cctx, cancel := context.WithTimeout(ctx, spotifyCallTimeout)
			t, err := a.spotify.GetTrack(cctx, d.TrackID)
			cancel()
			if err == nil {
				track = &t
			} else {
				a.log.Warn("read spotify track", "track", d.TrackID, "err", err)
			}
		}
		cctx, cancel := context.WithTimeout(ctx, spotifyCallTimeout)
		err := a.spotify.AddPlaylistItems(cctx, p.PlaylistID, []string{d.SpotifyURI()})
		cancel()
		if err != nil {
			return nil, fmt.Errorf("add to spotify playlist: %w", err)
		}
		return func(ctx context.Context, q store.Queries) error {
			if _, err := q.FindDal(ctx, d.ID); errors.Is(err, store.ErrNotFound) {
				// Removed while it was being added: take it off again (and
				// put back a Dal of the same track added since).
				return a.scheduleDalTorles(ctx, q, d.EsemenyID, d.TrackID)
			} else if err != nil {
				return err
			}
			if track != nil {
				if err := q.SetDalTrack(ctx, d.ID, track.Name, strings.Join(track.Artists, ", ")); err != nil {
					return err
				}
			}
			return q.SetDalFelkerult(ctx, d.ID, a.clock.Now())
		}, nil
	}, nil
}

// runDalTorles removes a removed Dal's track from the playlist. Spotify
// removes every copy of it, so if the track is on the list again (added
// back meanwhile), its finish adds the new Dal again.
func (a *App) runDalTorles(ctx context.Context, q store.Queries, j store.Job) (durableCall, error) {
	var payload dalTorlesPayload
	if err := jobPayload(j, &payload); err != nil {
		return nil, err
	}
	if !a.spotifyConfigured() {
		return nil, nil
	}
	p, err := q.FindLejatszasiListaPlaylist(ctx, j.EsemenyID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return func(ctx context.Context) (func(context.Context, store.Queries) error, error) {
		cctx, cancel := context.WithTimeout(ctx, spotifyCallTimeout)
		defer cancel()
		if err := a.spotify.RemovePlaylistItems(cctx, p.PlaylistID, []string{domain.SpotifyTrackURI(payload.Track)}); err != nil {
			return nil, fmt.Errorf("remove from spotify playlist: %w", err)
		}
		return func(ctx context.Context, q store.Queries) error {
			d, err := q.FindDalByTrack(ctx, j.EsemenyID, payload.Track)
			if errors.Is(err, store.ErrNotFound) {
				return nil
			}
			if err != nil {
				return err
			}
			if err := q.ClearDalFelkerult(ctx, d.ID); err != nil {
				return err
			}
			return a.scheduleDalHozzaadas(ctx, q, d)
		}, nil
	}, nil
}

// lejatszasiListaSummary is the Kiegeszito's fragment of the Discord
// summary line: "🎵 3 dal" once it has Dalok.
func lejatszasiListaSummary(ctx context.Context, t *kiegeszitoTx) (string, error) {
	dalok, err := t.q.ListDalok(ctx, t.e.ID)
	if err != nil || len(dalok) == 0 {
		return "", err
	}
	return fmt.Sprintf("🎵 %d dal", len(dalok)), nil
}
