package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"squadsync-be/internal/gateway"
)

// fakeSpotifyToken answers the code exchange: "good" gives a refresh token.
func fakeSpotifyToken(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.Form.Get("code") != "good" || r.Form.Get("redirect_uri") != spotifyRedirectURI {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, `{"error":"invalid_grant"}`)
			return
		}
		_, _ = io.WriteString(w, `{"access_token":"at","expires_in":3600,"refresh_token":"owner-refresh"}`)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func callback(t *testing.T, h http.Handler, query string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/callback?"+query, nil))
	return rec
}

func TestSpotifyAuthCallback(t *testing.T) {
	srv := fakeSpotifyToken(t)
	client := &gateway.SpotifyClient{ClientID: "c", ClientSecret: "s", TokenURL: srv.URL, HTTPClient: srv.Client()}

	t.Run("a wrong state is refused and ignored", func(t *testing.T) {
		done := make(chan spotifyAuthResult, 1)
		h := spotifyCallbackHandler(client, "st4te", done)
		for _, q := range []string{"state=other&code=good", "code=good"} {
			if rec := callback(t, h, q); rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "state") {
				t.Fatalf("%s: %d %s, want 400 about the state", q, rec.Code, rec.Body)
			}
		}
		select {
		case r := <-done:
			t.Fatalf("a wrong state ended the wait: %+v", r)
		default:
		}
		// The real redirect still works afterwards.
		if rec := callback(t, h, "state=st4te&code=good"); rec.Code != http.StatusOK {
			t.Fatalf("good redirect: %d %s", rec.Code, rec.Body)
		}
		if r := <-done; r.err != nil || r.token != "owner-refresh" {
			t.Fatalf("result = %+v, want the refresh token", r)
		}
	})

	t.Run("an error redirect ends the wait with the error", func(t *testing.T) {
		done := make(chan spotifyAuthResult, 1)
		h := spotifyCallbackHandler(client, "st4te", done)
		if rec := callback(t, h, "state=st4te&error=access_denied"); rec.Code != http.StatusBadRequest {
			t.Fatalf("error redirect: %d %s, want 400", rec.Code, rec.Body)
		}
		if r := <-done; r.err == nil || !strings.Contains(r.err.Error(), "access_denied") || r.token != "" {
			t.Fatalf("result = %+v, want the access_denied error", r)
		}
	})

	t.Run("a refused code ends the wait with the error", func(t *testing.T) {
		done := make(chan spotifyAuthResult, 1)
		h := spotifyCallbackHandler(client, "st4te", done)
		if rec := callback(t, h, "state=st4te&code=bad"); rec.Code != http.StatusBadGateway {
			t.Fatalf("bad code: %d %s, want 502", rec.Code, rec.Body)
		}
		if r := <-done; r.err == nil {
			t.Fatalf("result = %+v, want an error", r)
		}
	})
}
