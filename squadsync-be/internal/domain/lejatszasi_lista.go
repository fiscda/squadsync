package domain

import "time"

// LejatszasiListaPlaylist is an Esemeny's Spotify playlist on the owner
// account (ADR-0006).
type LejatszasiListaPlaylist struct {
	EsemenyID  string
	PlaylistID string
	// URL opens the playlist in Spotify.
	URL       string
	CreatedAt time.Time
}

// Dal is one Spotify track on an Esemeny's Lejatszasi lista.
type Dal struct {
	ID        string
	EsemenyID string
	// TrackID is the Spotify track id.
	TrackID string
	// Cim and Eloadok are the track's name and artists ("A, B") as Spotify
	// gave them, "" until known.
	Cim     string
	Eloadok string
	// AddedBy is the Felhasznalo who added it; AddedByName their name.
	AddedBy     string
	AddedByName string
	// FelkerultAt is when it was added to the Spotify playlist, nil until
	// then.
	FelkerultAt *time.Time
	CreatedAt   time.Time
}

// SpotifyURI is the Dal's track as Spotify's API names it.
func (d Dal) SpotifyURI() string { return SpotifyTrackURI(d.TrackID) }

// SpotifyURL opens the Dal's track in Spotify.
func (d Dal) SpotifyURL() string { return "https://open.spotify.com/track/" + d.TrackID }

// SpotifyTrackURI is a track's URI, spotify:track:<id>.
func SpotifyTrackURI(trackID string) string { return "spotify:track:" + trackID }
