package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Spotify's accounts and Web API endpoints.
const (
	SpotifyAuthorizeURL = "https://accounts.spotify.com/authorize"
	SpotifyTokenURL     = "https://accounts.spotify.com/api/token"
	SpotifyAPIBase      = "https://api.spotify.com/v1"
)

// SpotifyScopes are the only scopes the owner grants (ADR-0006): creating
// public playlists and changing them.
const SpotifyScopes = "playlist-modify-public playlist-modify-private"

// spotifyPlaylistDescription is the description of every created playlist.
const spotifyPlaylistDescription = "A Squad Sync esemény közös lejátszási listája."

// SpotifyClient is the real Spotify, on plain net/http. It acts as the one
// owner account (ADR-0006): it uses the Spotify app of SPOTIFY_CLIENT_ID and
// SPOTIFY_CLIENT_SECRET with the owner's SPOTIFY_REFRESH_TOKEN, and keeps
// the access token in memory, refreshing it when it expires. Should Spotify
// hand out a new refresh token, it is used from then on (until a restart,
// when the configured one is used again; Spotify keeps it valid).
type SpotifyClient struct {
	ClientID     string
	ClientSecret string
	RefreshToken string
	// The URLs default to SpotifyTokenURL and SpotifyAPIBase.
	TokenURL string
	APIBase  string
	// HTTPClient defaults to the gateways' shared client (defaultHTTPClient).
	HTTPClient *http.Client

	mu      sync.Mutex
	token   string
	expires time.Time
	rotated string
}

var _ Spotify = (*SpotifyClient)(nil)

// SpotifyAuthorizeLink is the URL of Spotify's consent page for the owner
// authorization (squadsync spotify-auth), with the redirect URI and state.
func SpotifyAuthorizeLink(clientID, redirectURI, state string) string {
	q := url.Values{
		"client_id":     {clientID},
		"response_type": {"code"},
		"redirect_uri":  {redirectURI},
		"scope":         {SpotifyScopes},
		"state":         {state},
		"show_dialog":   {"true"},
	}
	return SpotifyAuthorizeURL + "?" + q.Encode()
}

type spotifyTokenResponse struct {
	AccessToken  string `json:"access_token"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	Error        string `json:"error"`
	Description  string `json:"error_description"`
}

// postToken calls the token endpoint with the form, authenticating the app
// with HTTP Basic. A 400 with invalid_grant comes back as errInvalidGrant.
func (c *SpotifyClient) postToken(ctx context.Context, form url.Values) (spotifyTokenResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, orDefault(c.TokenURL, SpotifyTokenURL), strings.NewReader(form.Encode()))
	if err != nil {
		return spotifyTokenResponse{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(c.ClientID, c.ClientSecret)
	status, body, err := doRequest(orDefaultClient(c.HTTPClient), req)
	if err != nil {
		return spotifyTokenResponse{}, err
	}
	var tr spotifyTokenResponse
	_ = json.Unmarshal(body, &tr)
	if status < 200 || status > 299 {
		if tr.Error == "invalid_grant" {
			return tr, fmt.Errorf("%w (%s)", errInvalidGrant, tr.Description)
		}
		return tr, fmt.Errorf("spotify token endpoint: status %d: %s", status, trimBody(body))
	}
	if tr.AccessToken == "" {
		return tr, errors.New("spotify token endpoint: no access token returned")
	}
	return tr, nil
}

// ExchangeCode trades the owner's authorization code for a refresh token.
// redirectURI must be the one the authorization was started with.
func (c *SpotifyClient) ExchangeCode(ctx context.Context, code, redirectURI string) (string, error) {
	tr, err := c.postToken(ctx, url.Values{
		"grant_type":   {"authorization_code"},
		"code":         {code},
		"redirect_uri": {redirectURI},
	})
	if err != nil {
		return "", fmt.Errorf("spotify code exchange: %w", err)
	}
	if tr.RefreshToken == "" {
		return "", errors.New("spotify code exchange: no refresh token returned")
	}
	return tr.RefreshToken, nil
}

// accessToken returns a valid access token, from memory unless force.
func (c *SpotifyClient) accessToken(ctx context.Context, force bool) (string, error) {
	c.mu.Lock()
	token, expires, refresh := c.token, c.expires, c.RefreshToken
	if c.rotated != "" {
		refresh = c.rotated
	}
	c.mu.Unlock()
	if !force && token != "" && time.Now().Before(expires) {
		return token, nil
	}
	tr, err := c.postToken(ctx, url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {refresh},
	})
	if errors.Is(err, errInvalidGrant) {
		c.forget()
		return "", fmt.Errorf("%w: %v", ErrSpotifyTokenRevoked, err)
	}
	if err != nil {
		return "", fmt.Errorf("spotify token refresh: %w", err)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.token = tr.AccessToken
	// A minute early, so a token never expires mid-request.
	c.expires = time.Now().Add(time.Duration(tr.ExpiresIn)*time.Second - time.Minute)
	if tr.RefreshToken != "" {
		c.rotated = tr.RefreshToken
	}
	return c.token, nil
}

func (c *SpotifyClient) forget() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.token = ""
}

// api calls the Web API with the access token and returns the status and
// body. A 401 is retried once with a fresh token; a second one means the
// token is refused.
func (c *SpotifyClient) api(ctx context.Context, method, path string, payload any) (int, []byte, error) {
	var body []byte
	if payload != nil {
		var err error
		if body, err = json.Marshal(payload); err != nil {
			return 0, nil, err
		}
	}
	for attempt := range 2 {
		token, err := c.accessToken(ctx, attempt > 0)
		if err != nil {
			return 0, nil, err
		}
		req, err := http.NewRequestWithContext(ctx, method, orDefault(c.APIBase, SpotifyAPIBase)+path, bytes.NewReader(body))
		if err != nil {
			return 0, nil, err
		}
		req.Header.Set("Authorization", "Bearer "+token)
		if payload != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		status, resBody, err := doRequest(orDefaultClient(c.HTTPClient), req)
		if err != nil {
			return 0, nil, err
		}
		if status != http.StatusUnauthorized {
			return status, resBody, nil
		}
	}
	c.forget()
	return 0, nil, fmt.Errorf("%w: web API answered 401", ErrSpotifyTokenRevoked)
}

func spotifyStatusError(what string, status int, body []byte) error {
	return fmt.Errorf("spotify %s: status %d: %s", what, status, trimBody(body))
}

func success(status int) bool { return status >= 200 && status <= 299 }

// doRequest sends req and returns the status and (bounded) body.
func doRequest(client *http.Client, req *http.Request) (int, []byte, error) {
	res, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return 0, nil, err
	}
	return res.StatusCode, body, nil
}

// CreatePlaylist creates a public playlist on the owner account.
func (c *SpotifyClient) CreatePlaylist(ctx context.Context, name string) (Playlist, error) {
	status, body, err := c.api(ctx, http.MethodPost, "/me/playlists", map[string]any{
		"name":        name,
		"public":      true,
		"description": spotifyPlaylistDescription,
	})
	if err != nil {
		return Playlist{}, err
	}
	if !success(status) {
		return Playlist{}, spotifyStatusError("create playlist", status, body)
	}
	var p struct {
		ID           string `json:"id"`
		ExternalURLs struct {
			Spotify string `json:"spotify"`
		} `json:"external_urls"`
	}
	if err := json.Unmarshal(body, &p); err != nil || p.ID == "" {
		return Playlist{}, fmt.Errorf("spotify create playlist: no id in %s", trimBody(body))
	}
	link := p.ExternalURLs.Spotify
	if link == "" {
		link = "https://open.spotify.com/playlist/" + p.ID
	}
	return Playlist{ID: p.ID, URL: link}, nil
}

func playlistItemsPath(playlistID string) string {
	return "/playlists/" + url.PathEscape(playlistID) + "/items"
}

// AddPlaylistItems appends the items to the playlist.
func (c *SpotifyClient) AddPlaylistItems(ctx context.Context, playlistID string, uris []string) error {
	status, body, err := c.api(ctx, http.MethodPost, playlistItemsPath(playlistID), map[string]any{"uris": uris})
	if err != nil {
		return err
	}
	if !success(status) {
		return spotifyStatusError("add playlist items", status, body)
	}
	return nil
}

// RemovePlaylistItems removes every occurrence of the items.
func (c *SpotifyClient) RemovePlaylistItems(ctx context.Context, playlistID string, uris []string) error {
	type item struct {
		URI string `json:"uri"`
	}
	items := make([]item, len(uris))
	for n, u := range uris {
		items[n] = item{URI: u}
	}
	status, body, err := c.api(ctx, http.MethodDelete, playlistItemsPath(playlistID), map[string]any{"items": items})
	if err != nil {
		return err
	}
	if !success(status) {
		return spotifyStatusError("remove playlist items", status, body)
	}
	return nil
}

// GetTrack reads a track. A 404, or a 400 for a malformed id, means there
// is no such track.
func (c *SpotifyClient) GetTrack(ctx context.Context, trackID string) (SpotifyTrack, error) {
	status, body, err := c.api(ctx, http.MethodGet, "/tracks/"+url.PathEscape(trackID), nil)
	if err != nil {
		return SpotifyTrack{}, err
	}
	if status == http.StatusNotFound || status == http.StatusBadRequest {
		return SpotifyTrack{}, fmt.Errorf("%w: %s", ErrSpotifyTrackNotFound, trimBody(body))
	}
	if !success(status) {
		return SpotifyTrack{}, spotifyStatusError("get track", status, body)
	}
	var t struct {
		ID      string `json:"id"`
		Name    string `json:"name"`
		Artists []struct {
			Name string `json:"name"`
		} `json:"artists"`
	}
	if err := json.Unmarshal(body, &t); err != nil {
		return SpotifyTrack{}, fmt.Errorf("spotify get track: %w", err)
	}
	out := SpotifyTrack{ID: t.ID, Name: t.Name, Artists: []string{}}
	for _, a := range t.Artists {
		if a.Name != "" {
			out.Artists = append(out.Artists, a.Name)
		}
	}
	return out, nil
}
