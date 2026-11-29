package gateway_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"squadsync-be/internal/gateway"
)

// fakeSpotifyAPI stands in for Spotify's token endpoint and Web API.
type fakeSpotifyAPI struct {
	mu       sync.Mutex
	revoked  bool
	tokens   int
	expire   bool // answer the next API call with 401
	requests []string
	bodies   []string
}

func (f *fakeSpotifyAPI) server(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/token", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if id, secret, ok := r.BasicAuth(); !ok || id != "client" || secret != "secret" {
			http.Error(w, `{"error":"invalid_client"}`, http.StatusUnauthorized)
			return
		}
		_ = r.ParseForm()
		switch r.Form.Get("grant_type") {
		case "authorization_code":
			if r.Form.Get("code") != "good-code" || r.Form.Get("redirect_uri") != "http://127.0.0.1:8888/callback" {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = io.WriteString(w, `{"error":"invalid_grant","error_description":"Invalid authorization code"}`)
				return
			}
			_, _ = io.WriteString(w, `{"access_token":"at-0","expires_in":3600,"refresh_token":"owner-refresh"}`)
		case "refresh_token":
			if f.revoked || r.Form.Get("refresh_token") != "owner-refresh" {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = io.WriteString(w, `{"error":"invalid_grant","error_description":"Refresh token revoked"}`)
				return
			}
			f.tokens++
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "at-" + string(rune('0'+f.tokens)), "expires_in": 3600})
		}
	})
	api := func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if f.expire {
			f.expire = false
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer at-") {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		body, _ := io.ReadAll(r.Body)
		f.requests = append(f.requests, r.Method+" "+r.URL.Path)
		f.bodies = append(f.bodies, string(body))
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/me/playlists":
			w.WriteHeader(http.StatusCreated)
			_, _ = io.WriteString(w, `{"id":"pl1","external_urls":{"spotify":"https://open.spotify.com/playlist/pl1"}}`)
		case r.URL.Path == "/v1/playlists/pl1/items":
			if r.Method == http.MethodPost {
				w.WriteHeader(http.StatusCreated)
			}
			_, _ = io.WriteString(w, `{"snapshot_id":"s1"}`)
		case r.URL.Path == "/v1/tracks/known":
			_, _ = io.WriteString(w, `{"id":"known","name":"Dal","artists":[{"name":"A"},{"name":"B"}]}`)
		case strings.HasPrefix(r.URL.Path, "/v1/tracks/"):
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, `{"error":{"status":404,"message":"Not found."}}`)
		default:
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = io.WriteString(w, strings.Repeat("boom ", 200))
		}
	}
	mux.HandleFunc("/v1/", api)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func newSpotifyClient(srv *httptest.Server) *gateway.SpotifyClient {
	return &gateway.SpotifyClient{
		ClientID: "client", ClientSecret: "secret", RefreshToken: "owner-refresh",
		TokenURL: srv.URL + "/api/token", APIBase: srv.URL + "/v1", HTTPClient: srv.Client(),
	}
}

func TestSpotifyClientManagesPlaylists(t *testing.T) {
	f := &fakeSpotifyAPI{}
	srv := f.server(t)
	c := newSpotifyClient(srv)
	ctx := context.Background()

	p, err := c.CreatePlaylist(ctx, "Buli – Squad Sync")
	if err != nil || p.ID != "pl1" || p.URL != "https://open.spotify.com/playlist/pl1" {
		t.Fatalf("CreatePlaylist = %+v, %v", p, err)
	}
	if err := c.AddPlaylistItems(ctx, "pl1", []string{"spotify:track:x"}); err != nil {
		t.Fatalf("AddPlaylistItems: %v", err)
	}
	// An expired access token is refreshed once.
	f.expire = true
	if err := c.RemovePlaylistItems(ctx, "pl1", []string{"spotify:track:x"}); err != nil {
		t.Fatalf("RemovePlaylistItems: %v", err)
	}
	tr, err := c.GetTrack(ctx, "known")
	if err != nil || tr.Name != "Dal" || strings.Join(tr.Artists, ",") != "A,B" {
		t.Fatalf("GetTrack = %+v, %v", tr, err)
	}
	if _, err := c.GetTrack(ctx, "missing"); !errors.Is(err, gateway.ErrSpotifyTrackNotFound) {
		t.Fatalf("GetTrack(missing): err = %v, want ErrSpotifyTrackNotFound", err)
	}

	want := []string{"POST /v1/me/playlists", "POST /v1/playlists/pl1/items", "DELETE /v1/playlists/pl1/items", "GET /v1/tracks/known", "GET /v1/tracks/missing"}
	if strings.Join(f.requests, "|") != strings.Join(want, "|") {
		t.Fatalf("requests = %v, want %v", f.requests, want)
	}
	var create map[string]any
	_ = json.Unmarshal([]byte(f.bodies[0]), &create)
	if create["name"] != "Buli – Squad Sync" || create["public"] != true {
		t.Fatalf("create body = %s", f.bodies[0])
	}
	if f.bodies[1] != `{"uris":["spotify:track:x"]}` || f.bodies[2] != `{"items":[{"uri":"spotify:track:x"}]}` {
		t.Fatalf("item bodies = %q, %q", f.bodies[1], f.bodies[2])
	}
	if f.tokens != 2 {
		t.Fatalf("token refreshes = %d, want 2 (first use and after the 401)", f.tokens)
	}
}

func TestSpotifyClientErrors(t *testing.T) {
	f := &fakeSpotifyAPI{}
	srv := f.server(t)
	c := newSpotifyClient(srv)
	ctx := context.Background()

	// An error body is trimmed.
	err := c.AddPlaylistItems(ctx, "other", []string{"spotify:track:x"})
	if err == nil || !strings.Contains(err.Error(), "status 500") || len(err.Error()) > 400 {
		t.Fatalf("err = %v, want a short status 500 error", err)
	}

	f.revoked = true
	if _, err := newSpotifyClient(srv).CreatePlaylist(ctx, "x"); !errors.Is(err, gateway.ErrSpotifyTokenRevoked) {
		t.Fatalf("revoked: err = %v, want ErrSpotifyTokenRevoked", err)
	}
}

func TestSpotifyOwnerAuthorization(t *testing.T) {
	f := &fakeSpotifyAPI{}
	srv := f.server(t)
	c := newSpotifyClient(srv)
	ctx := context.Background()
	redirect := "http://127.0.0.1:8888/callback"

	link, err := url.Parse(gateway.SpotifyAuthorizeLink("client", redirect, "st4te"))
	if err != nil {
		t.Fatal(err)
	}
	q := link.Query()
	if link.Host != "accounts.spotify.com" || q.Get("client_id") != "client" || q.Get("redirect_uri") != redirect ||
		q.Get("state") != "st4te" || q.Get("scope") != "playlist-modify-public playlist-modify-private" || q.Get("response_type") != "code" {
		t.Fatalf("authorize link = %s", link)
	}

	token, err := c.ExchangeCode(ctx, "good-code", redirect)
	if err != nil || token != "owner-refresh" {
		t.Fatalf("ExchangeCode = %q, %v", token, err)
	}
	if _, err := c.ExchangeCode(ctx, "bad-code", redirect); err == nil {
		t.Fatal("a bad code was accepted")
	}
}
