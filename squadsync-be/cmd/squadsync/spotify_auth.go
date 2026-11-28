package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"squadsync-be/internal/gateway"
)

// The owner authorization (ADR-0006): run once by the owner of the Spotify
// account every Lejatszasi lista lives on. Spotify accepts only HTTPS or a
// loopback IP literal as a redirect URI (never "localhost"), so the
// callback listens on 127.0.0.1. Register spotifyRedirectURI in the
// Spotify app.
const (
	spotifyCallbackAddr = "127.0.0.1:8888"
	spotifyRedirectURI  = "http://" + spotifyCallbackAddr + "/callback"
	spotifyAuthTimeout  = 10 * time.Minute
)

// runSpotifyAuth prints Spotify's consent URL, waits for the redirect on
// the local listener, exchanges the code and prints the refresh token for
// SPOTIFY_REFRESH_TOKEN.
func runSpotifyAuth(ctx context.Context, out io.Writer) error {
	clientID := strings.TrimSpace(os.Getenv("SPOTIFY_CLIENT_ID"))
	clientSecret := strings.TrimSpace(os.Getenv("SPOTIFY_CLIENT_SECRET"))
	if clientID == "" || clientSecret == "" {
		return errors.New("SPOTIFY_CLIENT_ID and SPOTIFY_CLIENT_SECRET are required (see README.md)")
	}
	stateBytes := make([]byte, 16)
	if _, err := rand.Read(stateBytes); err != nil {
		return err
	}
	state := hex.EncodeToString(stateBytes)
	client := &gateway.SpotifyClient{ClientID: clientID, ClientSecret: clientSecret}

	ln, err := net.Listen("tcp", spotifyCallbackAddr)
	if err != nil {
		return fmt.Errorf("listen on %s for Spotify's redirect: %w", spotifyCallbackAddr, err)
	}
	type result struct {
		token string
		err   error
	}
	done := make(chan result, 1)
	finish := func(r result) {
		select {
		case done <- r:
		default:
		}
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /callback", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("state") != state {
			http.Error(w, "A state nem egyezik. Indítsd újra: make spotify-auth", http.StatusBadRequest)
			return
		}
		if e := q.Get("error"); e != "" {
			http.Error(w, "A Spotify hibát jelzett: "+e, http.StatusBadRequest)
			finish(result{err: fmt.Errorf("spotify refused the authorization: %s", e)})
			return
		}
		cctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()
		token, err := client.ExchangeCode(cctx, q.Get("code"), spotifyRedirectURI)
		if err != nil {
			http.Error(w, "Nem sikerült a kód cseréje, részletek a terminálban.", http.StatusBadGateway)
			finish(result{err: err})
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = io.WriteString(w, "Kész! A refresh tokent a terminálban találod. Ezt az ablakot bezárhatod.\n")
		finish(result{token: token})
	})
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() { _ = srv.Serve(ln) }()
	defer func() {
		sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(sctx)
	}()

	fmt.Fprintf(out, "1. Make sure %s is a Redirect URI of your Spotify app.\n", spotifyRedirectURI)
	fmt.Fprintf(out, "2. Open this URL logged in as the owner (Premium) account, and agree:\n\n%s\n\n",
		gateway.SpotifyAuthorizeLink(clientID, spotifyRedirectURI, state))
	fmt.Fprintf(out, "Waiting for Spotify's redirect on %s (for %s)...\n", spotifyRedirectURI, spotifyAuthTimeout)

	timer := time.NewTimer(spotifyAuthTimeout)
	defer timer.Stop()
	select {
	case r := <-done:
		if r.err != nil {
			return r.err
		}
		fmt.Fprintf(out, "\nPut this line in the root .env, then restart the server:\n\nSPOTIFY_REFRESH_TOKEN=%s\n", r.token)
		return nil
	case <-timer.C:
		return errors.New("timed out waiting for Spotify's redirect")
	case <-ctx.Done():
		return ctx.Err()
	}
}
