package app_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"squadsync-be/internal/app"
	"squadsync-be/internal/apptest"
	"squadsync-be/internal/domain"
	"squadsync-be/internal/gateway"
)

// track is the nth made-up Spotify track id (22 base62 characters).
func track(n int) string { return fmt.Sprintf("%022d", n) }

func trackLink(n int) string {
	return "https://open.spotify.com/track/" + track(n) + "?si=abc123"
}

func runJobs(t *testing.T, h *apptest.Harness) {
	t.Helper()
	if err := h.App.RunDueJobs(context.Background()); err != nil {
		t.Fatalf("RunDueJobs: %v", err)
	}
}

// runJobsUntilIdle runs due jobs until none is left (jobs schedule
// follow-ups that run in the next round).
func runJobsUntilIdle(t *testing.T, h *apptest.Harness) {
	t.Helper()
	for range 10 {
		ids, err := h.Store.ListDueJobIDs(context.Background(), h.Clock.Now(), 100)
		if err != nil {
			t.Fatalf("ListDueJobIDs: %v", err)
		}
		if len(ids) == 0 {
			return
		}
		runJobs(t, h)
	}
	t.Fatal("jobs never ran out")
}

func pendingJobs(t *testing.T, h *apptest.Harness) int {
	t.Helper()
	ids, err := h.Store.ListDueJobIDs(context.Background(), h.Clock.Now().Add(24*time.Hour), 100)
	if err != nil {
		t.Fatalf("ListDueJobIDs: %v", err)
	}
	return len(ids)
}

func lejatszasiLista(t *testing.T, h *apptest.Harness, felhasznaloID, esemenyID string) app.LejatszasiLista {
	t.Helper()
	l, err := h.App.LejatszasiLista(context.Background(), felhasznaloID, esemenyID)
	if err != nil {
		t.Fatalf("LejatszasiLista(%s): %v", felhasznaloID, err)
	}
	return l
}

func addDal(t *testing.T, h *apptest.Harness, felhasznaloID, esemenyID, link string) domain.Dal {
	t.Helper()
	d, err := h.App.AddDal(context.Background(), felhasznaloID, esemenyID, link)
	if err != nil {
		t.Fatalf("AddDal(%s, %s): %v", felhasznaloID, link, err)
	}
	return d
}

func uris(ns ...int) []string {
	out := []string{}
	for _, n := range ns {
		out = append(out, "spotify:track:"+track(n))
	}
	return out
}

func expectItems(t *testing.T, h *apptest.Harness, playlistID string, want []string) {
	t.Helper()
	// Jobs due at the same moment run in no set order.
	got := h.Spotify.Items(playlistID)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Fatalf("playlist %s items = %v, want %v", playlistID, got, want)
	}
}

// partyWithLejatszasiLista has Anna propose an Esemeny in a Csoport with
// Bela and Cecil, switch Lejatszasi lista on and confirm it with Anna and
// Bela as Resztvevok (Cecil says nem). The playlist is created.
func partyWithLejatszasiLista(t *testing.T) (*apptest.Harness, app.EsemenyDetail) {
	t.Helper()
	h := apptest.New(t)
	c := csoportOf(t, h, "bela", "cecil")
	e := propose(t, h, "anna", c.ID, 2)
	switchKiegeszito(t, h, "anna", e.ID, domain.LejatszasiLista, true)
	d := detail(t, h, "anna", e.ID)
	answer(t, h, "anna", d, 0, domain.Igen)
	answer(t, h, "bela", d, 0, domain.Igen)
	answer(t, h, "cecil", d, 0, domain.Nem)
	confirm(t, h, "anna", d, 0)
	runJobsUntilIdle(t, h)
	return h, d
}

func TestSwitchingLejatszasiListaOnCreatesItsPlaylistOnce(t *testing.T) {
	h := apptest.New(t)
	ctx := context.Background()
	c := csoportOf(t, h, "bela")
	e := propose(t, h, "anna", c.ID, 1)

	switchKiegeszito(t, h, "anna", e.ID, domain.LejatszasiLista, true)
	if l := lejatszasiLista(t, h, "bela", e.ID); !l.Configured || l.Playlist != nil {
		t.Fatalf("before the job: %+v, want configured and the playlist still being created", l)
	}
	// Off and on again before the job ran: still one job.
	switchKiegeszito(t, h, "anna", e.ID, domain.LejatszasiLista, false)
	switchKiegeszito(t, h, "anna", e.ID, domain.LejatszasiLista, true)
	runJobsUntilIdle(t, h)
	if got := h.Spotify.CreatedPlaylists(); !slices.Equal(got, []string{"Társasjáték – Squad Sync"}) {
		t.Fatalf("created playlists = %v, want one named after the Esemeny", got)
	}
	l := lejatszasiLista(t, h, "bela", e.ID)
	if l.Playlist == nil || l.Playlist.PlaylistID != "playlist-1" || l.Playlist.URL != "https://open.spotify.com/playlist/playlist-1" {
		t.Fatalf("playlist = %+v, want playlist-1 with its link", l.Playlist)
	}

	// Switching off keeps the playlist; on again makes no second one.
	switchKiegeszito(t, h, "anna", e.ID, domain.LejatszasiLista, false)
	switchKiegeszito(t, h, "anna", e.ID, domain.LejatszasiLista, true)
	runJobsUntilIdle(t, h)
	if got := h.Spotify.CreatedPlaylists(); len(got) != 1 {
		t.Fatalf("created playlists after re-enabling = %v, want still one", got)
	}

	// A copy gets its own playlist.
	copied, err := h.App.CopyEsemeny(ctx, "bela", e.ID)
	if err != nil {
		t.Fatalf("CopyEsemeny: %v", err)
	}
	runJobsUntilIdle(t, h)
	if got := h.Spotify.CreatedPlaylists(); len(got) != 2 {
		t.Fatalf("created playlists after copying = %v, want a second one", got)
	}
	if l := lejatszasiLista(t, h, "bela", copied.ID); l.Playlist == nil || l.Playlist.PlaylistID != "playlist-2" {
		t.Fatalf("copy's playlist = %+v, want playlist-2", l.Playlist)
	}

	// Cancelling keeps it too.
	if err := h.App.CancelEsemeny(ctx, "anna", e.ID); err != nil {
		t.Fatalf("CancelEsemeny: %v", err)
	}
	if l := lejatszasiLista(t, h, "anna", e.ID); l.Playlist == nil || l.Playlist.PlaylistID != "playlist-1" {
		t.Fatalf("playlist after Elmaradt = %+v, want it kept", l.Playlist)
	}
	for _, c := range h.Spotify.Calls() {
		if c.Op != "create" {
			t.Fatalf("calls = %+v, want only creations", h.Spotify.Calls())
		}
	}
}

func TestAFailedPlaylistCreationIsRetried(t *testing.T) {
	h := apptest.New(t)
	c := csoportOf(t, h, "bela")
	e := propose(t, h, "anna", c.ID, 1)
	h.Spotify.FailNext(errors.New("spotify is down"))
	switchKiegeszito(t, h, "anna", e.ID, domain.LejatszasiLista, true)
	runJobs(t, h)
	if l := lejatszasiLista(t, h, "anna", e.ID); l.Playlist != nil {
		t.Fatalf("playlist after a failure = %+v, want none yet", l.Playlist)
	}
	h.Clock.Advance(time.Minute)
	runJobs(t, h)
	if l := lejatszasiLista(t, h, "anna", e.ID); l.Playlist == nil {
		t.Fatal("no playlist after the retry")
	}
}

func TestAResztvevoAddsADalAndItGoesOnThePlaylist(t *testing.T) {
	h, d := partyWithLejatszasiLista(t)
	h.Spotify.SetTrack(gateway.SpotifyTrack{ID: track(1), Name: "Never Gonna Give You Up", Artists: []string{"Rick Astley"}})

	dal := addDal(t, h, "bela", d.ID, trackLink(1))
	if dal.TrackID != track(1) || dal.Cim != "Never Gonna Give You Up" || dal.Eloadok != "Rick Astley" || dal.AddedBy != "bela" {
		t.Fatalf("dal = %+v", dal)
	}
	l := lejatszasiLista(t, h, "anna", d.ID)
	if len(l.Dalok) != 1 || l.Dalok[0].ID != dal.ID || l.Dalok[0].AddedByName != "bela" || l.Dalok[0].FelkerultAt != nil {
		t.Fatalf("dalok = %+v, want Bela's, not yet on Spotify", l.Dalok)
	}
	// The row is there; the add job is pending.
	expectItems(t, h, "playlist-1", []string{})
	if n := pendingJobs(t, h); n != 1 {
		t.Fatalf("pending jobs = %d, want the add job", n)
	}
	runJobsUntilIdle(t, h)
	expectItems(t, h, "playlist-1", uris(1))
	if l := lejatszasiLista(t, h, "anna", d.ID); l.Dalok[0].FelkerultAt == nil {
		t.Fatalf("dal = %+v, want it marked as on Spotify", l.Dalok[0])
	}

	// A URI and a localized link work too.
	addDal(t, h, "anna", d.ID, "spotify:track:"+track(2))
	addDal(t, h, "anna", d.ID, "https://open.spotify.com/intl-hu/track/"+track(3))
	runJobsUntilIdle(t, h)
	expectItems(t, h, "playlist-1", uris(1, 2, 3))
}

func TestADuplicateDalIsRefused(t *testing.T) {
	h, d := partyWithLejatszasiLista(t)
	addDal(t, h, "bela", d.ID, trackLink(1))
	for _, link := range []string{trackLink(1), "spotify:track:" + track(1)} {
		if _, err := h.App.AddDal(context.Background(), "anna", d.ID, link); !errors.Is(err, app.ErrDalDuplicate) {
			t.Fatalf("adding %s again: err = %v, want ErrDalDuplicate", link, err)
		}
	}
	if l := lejatszasiLista(t, h, "anna", d.ID); len(l.Dalok) != 1 {
		t.Fatalf("dalok = %+v, want one", l.Dalok)
	}
}

func TestAnInvalidLinkIsRefused(t *testing.T) {
	h, d := partyWithLejatszasiLista(t)
	ctx := context.Background()
	for _, link := range []string{
		"",
		"valami",
		"https://open.spotify.com/album/" + track(1),
		"https://open.spotify.com/track/tooshort",
		"https://example.com/track/" + track(1),
		"spotify:album:" + track(1),
		"https://spotify.link/abc",
	} {
		_, err := h.App.AddDal(ctx, "bela", d.ID, link)
		if !errors.Is(err, app.ErrDalLink) || !errors.Is(err, app.ErrInvalidInput) {
			t.Errorf("AddDal(%q): err = %v, want ErrDalLink", link, err)
		}
	}
	h.Spotify.MissingTrack(track(9))
	if _, err := h.App.AddDal(ctx, "bela", d.ID, trackLink(9)); !errors.Is(err, app.ErrDalNotFound) {
		t.Fatalf("a track Spotify doesn't know: err = %v, want ErrDalNotFound", err)
	}
	if l := lejatszasiLista(t, h, "anna", d.ID); len(l.Dalok) != 0 {
		t.Fatalf("dalok = %+v, want none", l.Dalok)
	}
}

func TestOnlyResztvevokAddDalokAndOnlyOnceVeglegesitve(t *testing.T) {
	h := apptest.New(t)
	ctx := context.Background()
	c := csoportOf(t, h, "bela", "cecil")
	addFelhasznalo(t, h, "dani", "dani") // not a Tag
	e := propose(t, h, "anna", c.ID, 1)
	d := detail(t, h, "anna", e.ID)

	if _, err := h.App.AddDal(ctx, "anna", e.ID, trackLink(1)); !errors.Is(err, app.ErrKiegeszitoOff) {
		t.Fatalf("while off: err = %v, want ErrKiegeszitoOff", err)
	}
	switchKiegeszito(t, h, "anna", e.ID, domain.LejatszasiLista, true)
	if _, err := h.App.AddDal(ctx, "anna", e.ID, trackLink(1)); !errors.Is(err, app.ErrDalClosed) {
		t.Fatalf("in Egyeztetes: err = %v, want ErrDalClosed", err)
	}
	if l := lejatszasiLista(t, h, "anna", e.ID); l.CanAdd {
		t.Fatal("CanAdd in Egyeztetes")
	}
	answer(t, h, "anna", d, 0, domain.Igen)
	answer(t, h, "bela", d, 0, domain.Igen)
	answer(t, h, "cecil", d, 0, domain.Talan)
	confirm(t, h, "anna", d, 0)

	if _, err := h.App.AddDal(ctx, "cecil", e.ID, trackLink(1)); !errors.Is(err, app.ErrNotResztvevo) {
		t.Fatalf("a Tag who isn't a Resztvevo: err = %v, want ErrNotResztvevo", err)
	}
	if l := lejatszasiLista(t, h, "cecil", e.ID); l.CanAdd {
		t.Fatal("CanAdd for a non-Resztvevo")
	}
	if _, err := h.App.AddDal(ctx, "dani", e.ID, trackLink(1)); !errors.Is(err, app.ErrNotFound) {
		t.Fatalf("a non-Tag: err = %v, want ErrNotFound", err)
	}
	if l := lejatszasiLista(t, h, "bela", e.ID); !l.CanAdd {
		t.Fatal("a Resztvevo can't add")
	}
	addDal(t, h, "bela", e.ID, trackLink(1))

	if err := h.App.CancelEsemeny(ctx, "anna", e.ID); err != nil {
		t.Fatalf("CancelEsemeny: %v", err)
	}
	if _, err := h.App.AddDal(ctx, "bela", e.ID, trackLink(2)); !errors.Is(err, app.ErrDalClosed) {
		t.Fatalf("once Elmaradt: err = %v, want ErrDalClosed", err)
	}
}

func TestADropOutKeepsTheirDalok(t *testing.T) {
	h, d := partyWithLejatszasiLista(t)
	addDal(t, h, "bela", d.ID, trackLink(1))
	answer(t, h, "bela", d, 0, domain.Nem)
	if l := lejatszasiLista(t, h, "anna", d.ID); len(l.Dalok) != 1 {
		t.Fatalf("dalok after Bela dropped out = %+v, want his kept", l.Dalok)
	}
}

func TestTheAdderOrTheSzervezoRemovesADal(t *testing.T) {
	h, d := partyWithLejatszasiLista(t)
	ctx := context.Background()
	belas := addDal(t, h, "bela", d.ID, trackLink(1))
	annas := addDal(t, h, "anna", d.ID, trackLink(2))
	runJobsUntilIdle(t, h)
	expectItems(t, h, "playlist-1", uris(1, 2))

	for _, who := range []string{"cecil", "bela"} {
		if err := h.App.RemoveDal(ctx, who, d.ID, annas.ID); !errors.Is(err, app.ErrNotPermitted) {
			t.Fatalf("%s removing Anna's: err = %v, want ErrNotPermitted", who, err)
		}
	}
	if err := h.App.RemoveDal(ctx, "bela", d.ID, "no-such-dal"); !errors.Is(err, app.ErrNotFound) {
		t.Fatalf("an unknown Dal: err = %v, want ErrNotFound", err)
	}
	l := lejatszasiLista(t, h, "bela", d.ID)
	if l.Dalok[0].ID != belas.ID || !l.Dalok[0].CanRemove || l.Dalok[1].CanRemove {
		t.Fatalf("Bela's view = %+v, want only his own removable", l.Dalok)
	}

	// The Szervezo removes Bela's, then Anna her own.
	if err := h.App.RemoveDal(ctx, "anna", d.ID, belas.ID); err != nil {
		t.Fatalf("the Szervezo removing Bela's: %v", err)
	}
	if n := pendingJobs(t, h); n != 1 {
		t.Fatalf("pending jobs = %d, want the remove job", n)
	}
	runJobsUntilIdle(t, h)
	expectItems(t, h, "playlist-1", uris(2))
	if err := h.App.RemoveDal(ctx, "anna", d.ID, annas.ID); err != nil {
		t.Fatalf("Anna removing her own: %v", err)
	}
	runJobsUntilIdle(t, h)
	expectItems(t, h, "playlist-1", []string{})
	if l := lejatszasiLista(t, h, "anna", d.ID); len(l.Dalok) != 0 {
		t.Fatalf("dalok = %+v, want none", l.Dalok)
	}

	// Once removed, it can be added again.
	addDal(t, h, "bela", d.ID, trackLink(1))
	runJobsUntilIdle(t, h)
	expectItems(t, h, "playlist-1", uris(1))
}

func TestADalRemovedBeforeItReachedSpotifyNeverDoes(t *testing.T) {
	h, d := partyWithLejatszasiLista(t)
	dal := addDal(t, h, "bela", d.ID, trackLink(1))
	if err := h.App.RemoveDal(context.Background(), "bela", d.ID, dal.ID); err != nil {
		t.Fatalf("RemoveDal: %v", err)
	}
	runJobsUntilIdle(t, h)
	expectItems(t, h, "playlist-1", []string{})
	for _, c := range h.Spotify.Calls() {
		if c.Op != "create" {
			t.Fatalf("calls = %+v, want none but the creation", h.Spotify.Calls())
		}
	}
}

func TestADalAddedWhileThePlaylistIsPendingIsAddedOnceItExists(t *testing.T) {
	h := apptest.New(t)
	c := csoportOf(t, h, "bela")
	e := propose(t, h, "anna", c.ID, 1)
	d := detail(t, h, "anna", e.ID)
	answer(t, h, "bela", d, 0, domain.Igen)
	confirm(t, h, "anna", d, 0)
	// Spotify is down when the playlist is first asked for.
	h.Spotify.FailNext(errors.New("spotify is down"))
	switchKiegeszito(t, h, "anna", e.ID, domain.LejatszasiLista, true)
	runJobs(t, h)

	addDal(t, h, "bela", e.ID, trackLink(1))
	addDal(t, h, "bela", e.ID, trackLink(2))
	if l := lejatszasiLista(t, h, "bela", e.ID); l.Playlist != nil || len(l.Dalok) != 2 {
		t.Fatalf("lista = %+v, want two Dalok waiting for the playlist", l)
	}
	h.Clock.Advance(time.Minute) // the creation's retry
	runJobsUntilIdle(t, h)
	expectItems(t, h, "playlist-1", uris(1, 2))
	for _, dal := range lejatszasiLista(t, h, "bela", e.ID).Dalok {
		if dal.FelkerultAt == nil {
			t.Fatalf("dal %+v not marked as on Spotify", dal)
		}
	}
}

func TestWithoutSpotifyNothingIsScheduled(t *testing.T) {
	h := apptest.New(t)
	h.App = app.New(app.Deps{Store: h.Store, Clock: h.Clock, Discord: h.Discord, Calendar: h.Calendar, Spotify: gateway.Disabled{}, WebURL: apptest.WebURL})
	c := csoportOf(t, h, "bela")
	e := propose(t, h, "anna", c.ID, 1)
	d := detail(t, h, "anna", e.ID)
	answer(t, h, "bela", d, 0, domain.Igen)
	confirm(t, h, "anna", d, 0)
	before := pendingJobs(t, h)

	switchKiegeszito(t, h, "anna", e.ID, domain.LejatszasiLista, true)
	if n := pendingJobs(t, h); n != before {
		t.Fatalf("pending jobs = %d, want still %d", n, before)
	}
	l := lejatszasiLista(t, h, "bela", e.ID)
	if l.Configured || l.Playlist != nil || l.CanAdd {
		t.Fatalf("lista = %+v, want not configured", l)
	}
	if _, err := h.App.AddDal(context.Background(), "bela", e.ID, trackLink(1)); !errors.Is(err, app.ErrSpotifyNotConfigured) {
		t.Fatalf("AddDal: err = %v, want ErrSpotifyNotConfigured", err)
	}
	if n := pendingJobs(t, h); n != before {
		t.Fatalf("pending jobs = %d, want still %d", n, before)
	}
}

func TestTheEsemenyMessageCountsTheDalok(t *testing.T) {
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
	switchKiegeszito(t, h, "anna", e.ID, domain.LejatszasiLista, true)
	answer(t, h, "anna", d, 0, domain.Igen)
	answer(t, h, "bela", d, 0, domain.Igen)
	confirm(t, h, "anna", d, 0)
	if got := lastSummary(); got != "" {
		t.Fatalf("summary without Dalok = %q, want none", got)
	}
	addDal(t, h, "bela", e.ID, trackLink(1))
	addDal(t, h, "anna", e.ID, trackLink(2))
	if got := lastSummary(); got != "🎵 2 dal" {
		t.Fatalf("summary = %q, want 🎵 2 dal", got)
	}
}

func TestLejatszasiListaEsemenyekAreThoseTheCallerCanAddTo(t *testing.T) {
	h, d := partyWithLejatszasiLista(t)
	ctx := context.Background()
	// Another Esemeny without Lejatszasi lista.
	other := propose(t, h, "anna", d.CsoportID, 1)
	od := detail(t, h, "anna", other.ID)
	answer(t, h, "bela", od, 0, domain.Igen)
	confirm(t, h, "anna", od, 0)

	for who, want := range map[string]int{"anna": 1, "bela": 1, "cecil": 0} {
		list, err := h.App.LejatszasiListaEsemenyek(ctx, who)
		if err != nil {
			t.Fatalf("LejatszasiListaEsemenyek(%s): %v", who, err)
		}
		if len(list) != want || (want == 1 && (list[0].ID != d.ID || list[0].CsoportName == "")) {
			t.Fatalf("%s's esemenyek = %+v, want %d", who, list, want)
		}
	}
}

func TestATrackRemovedAndAddedAgainBeforeTheRemovalRanIsOnThePlaylistOnce(t *testing.T) {
	h, d := partyWithLejatszasiLista(t)
	dal := addDal(t, h, "bela", d.ID, trackLink(1))
	runJobsUntilIdle(t, h)
	if err := h.App.RemoveDal(context.Background(), "bela", d.ID, dal.ID); err != nil {
		t.Fatalf("RemoveDal: %v", err)
	}
	// Added again while the removal is pending; its add may run first.
	addDal(t, h, "anna", d.ID, trackLink(1))
	runJobsUntilIdle(t, h)
	expectItems(t, h, "playlist-1", uris(1))
	l := lejatszasiLista(t, h, "anna", d.ID)
	if len(l.Dalok) != 1 || l.Dalok[0].AddedBy != "anna" || l.Dalok[0].FelkerultAt == nil {
		t.Fatalf("dalok = %+v, want Anna's, on Spotify", l.Dalok)
	}
}

func TestFailedAddsAndRemovalsAreRetried(t *testing.T) {
	h, d := partyWithLejatszasiLista(t)
	ctx := context.Background()

	// One failure: the backoff retries it. (The failures are set after
	// AddDal, whose track lookup would take them.)
	first := addDal(t, h, "bela", d.ID, trackLink(1))
	h.Spotify.FailNext(errors.New("spotify is down"))
	runJobs(t, h)
	expectItems(t, h, "playlist-1", []string{})
	h.Clock.Advance(time.Minute)
	runJobsUntilIdle(t, h)
	expectItems(t, h, "playlist-1", uris(1))

	// An add that gives up is retried on the next AddDal.
	addDal(t, h, "bela", d.ID, trackLink(2))
	h.Spotify.FailTimes(5, errors.New("spotify is down"))
	for range 5 {
		runJobs(t, h)
		h.Clock.Advance(3 * time.Hour)
	}
	if n := pendingJobs(t, h); n != 0 {
		t.Fatalf("pending jobs = %d, want the add given up", n)
	}
	expectItems(t, h, "playlist-1", uris(1))
	addDal(t, h, "bela", d.ID, trackLink(3))
	runJobsUntilIdle(t, h)
	expectItems(t, h, "playlist-1", uris(1, 2, 3))

	// And on switching on again.
	addDal(t, h, "bela", d.ID, trackLink(4))
	h.Spotify.FailTimes(5, errors.New("spotify is down"))
	for range 5 {
		runJobs(t, h)
		h.Clock.Advance(3 * time.Hour)
	}
	switchKiegeszito(t, h, "anna", d.ID, domain.LejatszasiLista, false)
	switchKiegeszito(t, h, "anna", d.ID, domain.LejatszasiLista, true)
	runJobsUntilIdle(t, h)
	expectItems(t, h, "playlist-1", uris(1, 2, 3, 4))

	// A failed removal is retried too.
	h.Spotify.FailNext(errors.New("spotify is down"))
	if err := h.App.RemoveDal(ctx, "bela", d.ID, first.ID); err != nil {
		t.Fatalf("RemoveDal: %v", err)
	}
	runJobs(t, h)
	expectItems(t, h, "playlist-1", uris(1, 2, 3, 4))
	h.Clock.Advance(time.Minute)
	runJobsUntilIdle(t, h)
	expectItems(t, h, "playlist-1", uris(2, 3, 4))
}

func TestAFelhasznaloVendegAddsADal(t *testing.T) {
	w := newVendegWorld(t)
	switchKiegeszito(t, w.h, "anna", w.d.ID, domain.LejatszasiLista, true)
	w = w.confirmed(t)
	runJobsUntilIdle(t, w.h)

	dal := addDal(t, w.h, "vera", w.d.ID, trackLink(1))
	if dal.AddedBy != "vera" || dal.AddedByName != "Vera" {
		t.Fatalf("dal = %+v, want Vera's", dal)
	}
	runJobsUntilIdle(t, w.h)
	expectItems(t, w.h, "playlist-1", uris(1))
	l := lejatszasiLista(t, w.h, "vera", w.d.ID)
	if !l.CanAdd || len(l.Dalok) != 1 || !l.Dalok[0].CanRemove {
		t.Fatalf("Vera's view = %+v", l)
	}
	list, err := w.h.App.LejatszasiListaEsemenyek(context.Background(), "vera")
	if err != nil || len(list) != 1 || list[0].ID != w.d.ID {
		t.Fatalf("Vera's esemenyek = %+v, %v", list, err)
	}
}

func TestADalIsAddedWhenTheTrackLookupTimesOut(t *testing.T) {
	h, d := partyWithLejatszasiLista(t)
	h.Spotify.StallNextLookup()
	dal := addDal(t, h, "bela", d.ID, trackLink(1))
	if dal.Cim != "" || dal.AddedByName != "bela" {
		t.Fatalf("dal = %+v, want it without a name yet", dal)
	}
	runJobsUntilIdle(t, h)
	expectItems(t, h, "playlist-1", uris(1))
	got := lejatszasiLista(t, h, "bela", d.ID).Dalok[0]
	if got.Cim != "Dal "+track(1) || got.Eloadok != "Előadó" || got.FelkerultAt == nil {
		t.Fatalf("dal after the job = %+v, want its name filled in", got)
	}
}

func TestSpotifyLinksAreReadCaseInsensitively(t *testing.T) {
	for link, want := range map[string]string{
		"HTTPS://OPEN.Spotify.COM/track/" + track(1) + "?si=x":      track(1),
		"open.spotify.com/track/" + track(2):                        track(2),
		"<https://open.spotify.com/intl-de/track/" + track(3) + ">": track(3),
	} {
		got, err := app.ParseSpotifyTrack(link)
		if err != nil || got != want {
			t.Errorf("ParseSpotifyTrack(%q) = %q, %v; want %q", link, got, err, want)
		}
	}
}
