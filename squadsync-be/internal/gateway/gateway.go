// Package gateway declares the outbound ports of the application core: the
// outside services it talks to. The core depends only on these interfaces.
// Tests use the recording fakes in gateway/gatewayfake; real implementations
// arrive with the tickets that need them.
//
// The interfaces are deliberately minimal. Grow them as tickets need more.
package gateway

import (
	"context"
	"errors"
	"time"
)

// ErrNotConfigured is returned by the Disabled gateways.
var ErrNotConfigured = errors.New("gateway: not configured")

// DiscordMessenger sends messages through the Discord bot.
type DiscordMessenger interface {
	// SendDM sends a direct message to one Discord account.
	SendDM(ctx context.Context, discordID string, content string) error
	// PostEsemenyMessage posts an Esemeny's message in a channel.
	PostEsemenyMessage(ctx context.Context, channelID string, m EsemenyMessage) (MessageRef, error)
	// SendVoteRequestDM asks one Discord account, by direct message, to
	// answer a new Esemeny.
	SendVoteRequestDM(ctx context.Context, discordID string, r VoteRequest) error
	// SendEsemenyDM sends an Esemeny's message to one Discord account by
	// direct message, with the vote request as text above it.
	SendEsemenyDM(ctx context.Context, discordID string, r VoteRequest, m EsemenyMessage) (MessageRef, error)
	// EditEsemenyMessage replaces an Esemeny's message posted earlier
	// (in a channel or a DM) with m, in place and without notifying anyone.
	EditEsemenyMessage(ctx context.Context, ref MessageRef, m EsemenyMessage) error
	// PostAnnouncement posts a short plain-text announcement of an
	// Esemeny's public moment (confirmed, reopened, cancelled) in a channel.
	PostAnnouncement(ctx context.Context, channelID string, a Announcement) (MessageRef, error)
	// SendAnnouncementDM sends the same announcement to one Discord account
	// by direct message, for a Csoport without a Csatorna.
	SendAnnouncementDM(ctx context.Context, discordID string, a Announcement) error
	// SendDropOutDM tells one Discord account of the Szervezo that a
	// Resztvevo dropped out.
	SendDropOutDM(ctx context.Context, discordID string, d DropOut) error
	// SendSzervezoDM tells one Discord account of a Tag that the Szervezo
	// role of an Esemeny was handed to them.
	SendSzervezoDM(ctx context.Context, discordID string, s SzervezoDM) error
	// SendEmlekeztetoDM reminds one Discord account of a confirmed Esemeny
	// that is coming up.
	SendEmlekeztetoDM(ctx context.Context, discordID string, e Emlekezteto) error
	// SendHataridoDM tells one Discord account of the Szervezo that the
	// voting Hatarido of an Esemeny passed, with how its Idopontok stand
	// and, if they fit, a confirm button for each.
	SendHataridoDM(ctx context.Context, discordID string, h HataridoDM) error
	// SendAutoDM tells one Discord account of a passenger that their Auto
	// is gone.
	SendAutoDM(ctx context.Context, discordID string, d AutoDM) error
	// SendSzallasDM tells one Discord account of a sleeper that their Szoba
	// is gone.
	SendSzallasDM(ctx context.Context, discordID string, d SzallasDM) error
	// SendElszamolasEmlekeztetoDM reminds one Discord account of a
	// Resztvevo to confirm their Kiadasok for the Elszamolas.
	SendElszamolasEmlekeztetoDM(ctx context.Context, discordID string, e ElszamolasEmlekezteto) error
	// SendElszamolasDM tells one Discord account of a Felhasznalo what the
	// calculated Elszamolas means for them, with a "megvolt" button on
	// each Utalas they pay.
	SendElszamolasDM(ctx context.Context, discordID string, d ElszamolasDM) error
	// PostKiegeszitoErtesites posts, in a channel, what the Kiegeszitok of
	// an Esemeny need the Resztvevok to decide.
	PostKiegeszitoErtesites(ctx context.Context, channelID string, n KiegeszitoErtesites) error
	// SendKiegeszitoErtesitesDM sends the same notification to one Discord
	// account by direct message.
	SendKiegeszitoErtesitesDM(ctx context.Context, discordID string, n KiegeszitoErtesites) error
}

// KiegeszitoErtesites tells the Resztvevok of an Esemeny what its
// Kiegeszitok need them to decide: Autok to bring, a Szavazas on food,
// Tetelek to claim. Its fields are plain text; the bot words and escapes
// them.
type KiegeszitoErtesites struct {
	EsemenyID string
	// Headline is fixed text from the core, e.g. "📋 Döntésre vár".
	Headline    string
	CsoportName string
	Title       string
	// Lines are one point each, e.g. "🍽 Kaja: szavazás – Szombat vacsora".
	Lines []string
	// AutoValasz asks for the "Hozok autót" and "Nem tudok" buttons, which
	// answer the Esemeny's Autoigeny.
	AutoValasz bool
	// Link is the Esemeny's web page. It may be a localhost URL, shown as
	// text.
	Link string
}

// ElszamolasEmlekezteto reminds a Resztvevo, 3 days after the Esemeny is
// Lezajlott, to confirm their Kiadasok. Its fields are plain text; the bot
// words and escapes them.
type ElszamolasEmlekezteto struct {
	CsoportName string
	Title       string
	// Link is the Esemeny's web page. It may be a localhost URL, shown as
	// text.
	Link string
}

// ElszamolasDM is one Felhasznalo's result of a calculated Elszamolas. Its
// fields are plain text; the bot words and escapes them. With neither
// Fizetendo nor Kapando, they are square.
type ElszamolasDM struct {
	EsemenyID   string
	CsoportName string
	Title       string
	// Fizetendo are the Utalasok they pay, each to Name.
	Fizetendo []ElszamolasUtalas
	// Kapando are the Utalasok they get, each from Name.
	Kapando []ElszamolasUtalas
	// Link is the Esemeny's web page. It may be a localhost URL, shown as
	// text.
	Link string
}

// MaxMegvoltButtons is how many "megvolt" buttons fit on one message: 5
// rows of 5. An ElszamolasDM with more Fizetendo gets none; they are marked
// on the web.
const MaxMegvoltButtons = 25

// ElszamolasUtalas is one Utalas in an ElszamolasDM.
type ElszamolasUtalas struct {
	// UtalasID identifies it, for its "megvolt" button.
	UtalasID string
	// Name is the other party.
	Name string
	// Amount is in whole HUF.
	Amount int
}

// SzallasDM tells a sleeper that their Szoba was deleted, so they claim a
// new Agy. Its fields are plain text; the bot words and escapes them.
type SzallasDM struct {
	// SzobaName is the name of the deleted Szoba.
	SzobaName string
	// Title is the Esemeny's title.
	Title string
	// Link is the Esemeny's web page.
	Link string
}

// AutoDM tells a passenger that their Auto is gone, so they look for
// another seat. Its fields are plain text; the bot words and escapes them.
type AutoDM struct {
	// SoforName is the Sofor whose Auto it was.
	SoforName string
	// Title is the Esemeny's title.
	Title string
	// Deleted is set when the Auto was deleted, not when its Sofor dropped
	// out ("kiesett").
	Deleted bool
	// Link is the Esemeny's web page.
	Link string
}

// SzervezoDM tells a Tag that they are the Szervezo of an Esemeny now. Its
// fields are plain text; the bot words and escapes them.
type SzervezoDM struct {
	CsoportName string
	// Title is the Esemeny's title.
	Title string
	// Link is the Esemeny's web page. It may be a localhost URL, shown as
	// text.
	Link string
}

// Emlekezteto reminds a Resztvevo of the confirmed Idopont of an Esemeny.
// Its fields are plain text; the bot words and escapes them.
type Emlekezteto struct {
	CsoportName string
	Title       string
	// Idopont is the confirmed Idopont's Budapest time, ready to show.
	Idopont string
	// Link is the Esemeny's web page. It may be a localhost URL, shown as
	// text.
	Link string
}

// HataridoDM tells the Szervezo that the voting Hatarido passed. Its fields
// are plain text; the bot words and escapes them.
type HataridoDM struct {
	EsemenyID   string
	CsoportName string
	Title       string
	// Idopontok are every Idopont, best Helyezes first.
	Idopontok []IdopontLine
	// ConfirmButtons asks for one confirm button per Idopont. It is set
	// only when they fit (at most MaxAnswerRows); otherwise the Szervezo
	// confirms on the web, at Link.
	ConfirmButtons bool
	// Link is the Esemeny's web page. It may be a localhost URL, shown as
	// text.
	Link string
}

// Announcement is a short plain-text message about a public moment of an
// Esemeny. Its fields are plain text; the bot words and escapes them.
type Announcement struct {
	// Headline is fixed text from the core, e.g. "✅ Véglegesítve".
	Headline    string
	CsoportName string
	Title       string
	// Detail is extra text after the title, such as the confirmed
	// Idopont's time, "" for none.
	Detail string
	// Link is the Esemeny's message in the Csatorna, or its web page.
	// It may be a localhost URL, shown as text.
	Link string
}

// DropOut tells the Szervezo that someone dropped from igen on the
// confirmed Idopont. Its fields are plain text; the bot words and escapes
// them.
type DropOut struct {
	// Name is who dropped out.
	Name        string
	CsoportName string
	Title       string
	// Link is the Esemeny's web page.
	Link string
	// Felszabadult is what the drop-out's released claims freed, e.g.
	// "2 db sátor, 1 db gázpalack"; "" for nothing.
	Felszabadult string
}

// VoteRequest asks a Tag to answer a new Esemeny. Its fields are plain
// text; the bot words and escapes them.
type VoteRequest struct {
	CsoportName string
	Title       string
	// ChannelMessageURL links to the Esemeny's post in the Csatorna, "" for
	// none.
	ChannelMessageURL string
	// WebURL links to the Esemeny's page on the web, "" for none.
	WebURL string
}

// MessageRef identifies one message the bot posted.
type MessageRef struct {
	ChannelID string
	MessageID string
}

// EsemenyMessage is what an Esemeny's Discord message says. The application
// core decides its content; the bot only lays it out (embed, buttons) and
// escapes the plain-text fields for Discord's markdown.
type EsemenyMessage struct {
	EsemenyID string
	Title     string
	// URL is the Esemeny's page on the web, set only when Discord accepts
	// it as an embed or button link (not for localhost).
	URL string
	// PageURL is the Esemeny's page on the web, always set: the bot links
	// it in the message's text, where Discord makes any http(s) URL
	// clickable (a footer never is).
	PageURL     string
	Description string
	CsoportName string
	// Allapot is the Esemeny's state, as shown (e.g. "Egyeztetés").
	Allapot      string
	SzervezoName string
	// HelyszinName and HelyszinURL (a Maps link) are both optional.
	HelyszinName string
	HelyszinURL  string
	// Idopontok are in chronological order. At most MaxAnswerRows of them
	// are Answerable.
	Idopontok []IdopontLine
	// Note is an extra line under the Idopontok, "" for none.
	Note string
	// WebButton asks for a link button to URL, for when the answer buttons
	// don't fit. It is never set without URL.
	WebButton bool
	// Resztvevok are the names of the Resztvevok, set only while the
	// Esemeny has a confirmed Idopont.
	Resztvevok []string
	// KiegeszitoSummary is the Kiegeszitok' summary line, e.g.
	// "🎒 2 hiányzik", "" when none is on.
	KiegeszitoSummary string
}

// MaxAnswerRows is how many Idopontok can have answer buttons: Discord
// allows 5 rows of components on a message.
const MaxAnswerRows = 5

// IdopontLine is one Idopont in an EsemenyMessage.
type IdopontLine struct {
	ID string
	// Label is its Budapest time, ready to show.
	Label string
	// Igen, Talan and Nem count the Tags (the Helyezes counts only them);
	// VendegIgen, VendegTalan and VendegNem the Vendegek on top.
	Igen, Talan, Nem                   int
	VendegIgen, VendegTalan, VendegNem int
	// Helyezes is 0 when nobody has answered it.
	Helyezes int
	// Answerable asks for igen/talán/nem buttons on it.
	Answerable bool
	// Confirmed marks the Esemeny's confirmed Idopont.
	Confirmed bool
	// Szabad is how many Tags are szabad on every day it covers, out of
	// Osszes Tags (their Raeres).
	Szabad, Osszes int
	// NincsRaeres means none of its days can have a Raeres (they are past
	// or beyond the window): show "–" instead of the counts.
	NincsRaeres bool
}

// DiscordIdentity is the Discord account behind an OAuth authorization.
type DiscordIdentity struct {
	// ID is the Discord user id.
	ID string
	// Name is the account's display name (or its username if it has none).
	Name string
}

// ErrDiscordCodeRejected means Discord refused an OAuth authorization code:
// it was invalid, expired, already used, or issued for another redirect URI.
var ErrDiscordCodeRejected = errors.New("gateway: discord rejected the authorization code")

// DiscordOAuth finds out which Discord account authorized the app, for
// linking a further Discord account to a Felhasznalo (ADR-0002).
type DiscordOAuth interface {
	// ExchangeCode exchanges an OAuth authorization code (scope identify)
	// for the identity of the Discord account that granted it. redirectURI
	// must be the one the authorization was started with. It fails with
	// ErrDiscordCodeRejected when Discord refuses the code.
	ExchangeCode(ctx context.Context, code, redirectURI string) (DiscordIdentity, error)
}

// CalendarEvent is one event in a Felhasznalo's dedicated "Squad Sync"
// Google calendar (ADR-0005).
type CalendarEvent struct {
	// ID is the Google event id, chosen by us (base32hex, 5 to 1024
	// characters), so writing the same event again never makes a duplicate.
	ID          string
	Title       string
	Description string
	// Location is free text ("" for none).
	Location string
	// Start and End bound the event. For an AllDay event they are Budapest
	// midnights: of the first day, and after the last day.
	Start  time.Time
	End    time.Time
	AllDay bool
	// Link is the Esemeny's web page.
	Link string
}

// Errors of GoogleCalendar.
var (
	// ErrGoogleCodeRejected means Google refused an OAuth authorization
	// code: invalid, expired, already used, or for another redirect URI.
	ErrGoogleCodeRejected = errors.New("gateway: google rejected the authorization code")
	// ErrGoogleTokenRevoked means Google refused the refresh token
	// (invalid_grant): the Felhasznalo revoked access, or it expired. Only
	// connecting again helps.
	ErrGoogleTokenRevoked = errors.New("gateway: google refused the refresh token")
	// ErrGoogleScopeMissing means the person didn't grant calendar access
	// (calendar.app.created) on Google's consent page.
	ErrGoogleScopeMissing = errors.New("gateway: google calendar access was not granted")
	// ErrGoogleCalendarGone means the calendar no longer exists (or the
	// token's account can't see it).
	ErrGoogleCalendarGone = errors.New("gateway: the google calendar no longer exists")
)

// GoogleCalendar writes to Felhasznalok's dedicated Google calendars, with
// the calendar.app.created scope only: it never sees their other calendars.
type GoogleCalendar interface {
	// ExchangeCalendarCode exchanges an OAuth authorization code for a
	// refresh token. redirectURI must be the one the authorization was
	// started with. It fails with ErrGoogleCodeRejected when Google refuses
	// the code, and with ErrGoogleScopeMissing when calendar access wasn't
	// granted.
	ExchangeCalendarCode(ctx context.Context, code, redirectURI string) (refreshToken string, err error)
	// CreateCalendar creates a secondary calendar and returns its id.
	CreateCalendar(ctx context.Context, refreshToken, name, timeZone string) (calendarID string, err error)
	// UpsertEvent creates the event, or replaces it (restoring it if it was
	// deleted). It fails with ErrGoogleCalendarGone when the calendar is
	// gone.
	UpsertEvent(ctx context.Context, refreshToken, calendarID string, event CalendarEvent) error
	// DeleteCalendar deletes the calendar; one already gone is no error.
	DeleteCalendar(ctx context.Context, refreshToken, calendarID string) error
	// DeleteEvent deletes the event; one that is already gone is no error.
	DeleteEvent(ctx context.Context, refreshToken, calendarID, eventID string) error
	// RevokeCalendarToken revokes the refresh token at Google.
	RevokeCalendarToken(ctx context.Context, refreshToken string) error
}

// Every GoogleCalendar call but ExchangeCalendarCode fails with
// ErrGoogleTokenRevoked when Google refuses the refresh token.

// Playlist is a Spotify playlist on the owner account (ADR-0006).
type Playlist struct {
	ID  string
	URL string
}

// SpotifyTrack is a Spotify track, for showing a Dal.
type SpotifyTrack struct {
	ID   string
	Name string
	// Artists are the names of its artists, in Spotify's order.
	Artists []string
}

// Errors of Spotify.
var (
	// ErrSpotifyTrackNotFound means Spotify has no track with the id.
	ErrSpotifyTrackNotFound = errors.New("gateway: spotify has no such track")
	// ErrSpotifyTokenRevoked means Spotify refused the owner's refresh
	// token: the owner revoked access, or the app's credentials changed.
	// Only running the owner authorization again helps.
	ErrSpotifyTokenRevoked = errors.New("gateway: spotify refused the refresh token")
)

// Spotify manages playlists on the single owner account (ADR-0006), with
// the owner's refresh token. Every call fails with ErrSpotifyTokenRevoked
// when Spotify refuses it.
type Spotify interface {
	// CreatePlaylist creates a public playlist with the given name
	// (POST /me/playlists).
	CreatePlaylist(ctx context.Context, name string) (Playlist, error)
	// AddPlaylistItems appends the items (spotify:track:<id> URIs) to the
	// playlist (POST /playlists/{id}/items), at most 100 at once.
	AddPlaylistItems(ctx context.Context, playlistID string, uris []string) error
	// RemovePlaylistItems removes every occurrence of the items from the
	// playlist (DELETE /playlists/{id}/items). An item that isn't on it is
	// no error.
	RemovePlaylistItems(ctx context.Context, playlistID string, uris []string) error
	// GetTrack reads a track (GET /tracks/{id}). It fails with
	// ErrSpotifyTrackNotFound when there is none.
	GetTrack(ctx context.Context, trackID string) (SpotifyTrack, error)
}

// Disabled implements every gateway and fails with ErrNotConfigured. The
// server uses it until a real implementation exists.
type Disabled struct{}

// SendDM implements DiscordMessenger.
func (Disabled) SendDM(context.Context, string, string) error { return ErrNotConfigured }

// ExchangeCode implements DiscordOAuth.
func (Disabled) ExchangeCode(context.Context, string, string) (DiscordIdentity, error) {
	return DiscordIdentity{}, ErrNotConfigured
}

// PostEsemenyMessage implements DiscordMessenger.
func (Disabled) PostEsemenyMessage(context.Context, string, EsemenyMessage) (MessageRef, error) {
	return MessageRef{}, ErrNotConfigured
}

// SendVoteRequestDM implements DiscordMessenger.
func (Disabled) SendVoteRequestDM(context.Context, string, VoteRequest) error {
	return ErrNotConfigured
}

// SendEsemenyDM implements DiscordMessenger.
func (Disabled) SendEsemenyDM(context.Context, string, VoteRequest, EsemenyMessage) (MessageRef, error) {
	return MessageRef{}, ErrNotConfigured
}

// EditEsemenyMessage implements DiscordMessenger.
func (Disabled) EditEsemenyMessage(context.Context, MessageRef, EsemenyMessage) error {
	return ErrNotConfigured
}

// PostAnnouncement implements DiscordMessenger.
func (Disabled) PostAnnouncement(context.Context, string, Announcement) (MessageRef, error) {
	return MessageRef{}, ErrNotConfigured
}

// SendAnnouncementDM implements DiscordMessenger.
func (Disabled) SendAnnouncementDM(context.Context, string, Announcement) error {
	return ErrNotConfigured
}

// SendDropOutDM implements DiscordMessenger.
func (Disabled) SendDropOutDM(context.Context, string, DropOut) error {
	return ErrNotConfigured
}

// SendSzervezoDM implements DiscordMessenger.
func (Disabled) SendSzervezoDM(context.Context, string, SzervezoDM) error {
	return ErrNotConfigured
}

// SendEmlekeztetoDM implements DiscordMessenger.
func (Disabled) SendEmlekeztetoDM(context.Context, string, Emlekezteto) error {
	return ErrNotConfigured
}

// SendHataridoDM implements DiscordMessenger.
func (Disabled) SendHataridoDM(context.Context, string, HataridoDM) error {
	return ErrNotConfigured
}

// SendAutoDM implements DiscordMessenger.
func (Disabled) SendAutoDM(context.Context, string, AutoDM) error {
	return ErrNotConfigured
}

// SendElszamolasEmlekeztetoDM implements DiscordMessenger.
func (Disabled) SendElszamolasEmlekeztetoDM(context.Context, string, ElszamolasEmlekezteto) error {
	return ErrNotConfigured
}

// SendElszamolasDM implements DiscordMessenger.
func (Disabled) SendElszamolasDM(context.Context, string, ElszamolasDM) error {
	return ErrNotConfigured
}

// SendSzallasDM implements DiscordMessenger.
func (Disabled) SendSzallasDM(context.Context, string, SzallasDM) error {
	return ErrNotConfigured
}

// PostKiegeszitoErtesites implements DiscordMessenger.
func (Disabled) PostKiegeszitoErtesites(context.Context, string, KiegeszitoErtesites) error {
	return ErrNotConfigured
}

// SendKiegeszitoErtesitesDM implements DiscordMessenger.
func (Disabled) SendKiegeszitoErtesitesDM(context.Context, string, KiegeszitoErtesites) error {
	return ErrNotConfigured
}

// ExchangeCalendarCode implements GoogleCalendar.
func (Disabled) ExchangeCalendarCode(context.Context, string, string) (string, error) {
	return "", ErrNotConfigured
}

// CreateCalendar implements GoogleCalendar.
func (Disabled) CreateCalendar(context.Context, string, string, string) (string, error) {
	return "", ErrNotConfigured
}

// UpsertEvent implements GoogleCalendar.
func (Disabled) UpsertEvent(context.Context, string, string, CalendarEvent) error {
	return ErrNotConfigured
}

// DeleteCalendar implements GoogleCalendar.
func (Disabled) DeleteCalendar(context.Context, string, string) error {
	return ErrNotConfigured
}

// DeleteEvent implements GoogleCalendar.
func (Disabled) DeleteEvent(context.Context, string, string, string) error {
	return ErrNotConfigured
}

// RevokeCalendarToken implements GoogleCalendar.
func (Disabled) RevokeCalendarToken(context.Context, string) error {
	return ErrNotConfigured
}

// CreatePlaylist implements Spotify.
func (Disabled) CreatePlaylist(context.Context, string) (Playlist, error) {
	return Playlist{}, ErrNotConfigured
}

// AddPlaylistItems implements Spotify.
func (Disabled) AddPlaylistItems(context.Context, string, []string) error {
	return ErrNotConfigured
}

// RemovePlaylistItems implements Spotify.
func (Disabled) RemovePlaylistItems(context.Context, string, []string) error {
	return ErrNotConfigured
}

// GetTrack implements Spotify.
func (Disabled) GetTrack(context.Context, string) (SpotifyTrack, error) {
	return SpotifyTrack{}, ErrNotConfigured
}
