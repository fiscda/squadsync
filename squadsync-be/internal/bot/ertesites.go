package bot

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/bwmarrin/discordgo"

	"squadsync-be/internal/app"
	"squadsync-be/internal/gateway"
)

// Kiegeszito notifications: what an Esemeny's Kiegeszitok need the
// Resztvevok to decide, one point a line, with the Autoigeny answer
// buttons when the core asks for them.

// autovalaszRoute is the route of the Autoigeny answer buttons. Their
// custom id is CustomID(autovalaszRoute, esemenyID, igen or nem): with a
// 32-character hex id it is at most 40 characters.
const autovalaszRoute = "av"

// The answers an Autoigeny button carries.
const (
	autovalaszIgen = "igen"
	autovalaszNem  = "nem"
)

// Text of a Kiegeszito notification and of its buttons.
const (
	ertesitesFormat     = "%s: **%s**"
	ertesitesLineFormat = "\n• %s"
	hozokAutotLabel     = "🚗 Hozok autót"
	nemTudokLabel       = "Nem tudok"
)

// Replies to an Autoigeny button.
const (
	autovalaszIgenDone   = "🚗 Köszi, felírtunk: hozol autót. A szabad helyeket a weboldalon add meg, az Autók résznél."
	autovalaszNemDone    = "Rendben, felírtuk: nem tudsz autót hozni."
	autovalaszNotFound   = "Ez az esemény már nem található, vagy nem vagy tagja a csoportjának."
	autovalaszNotNow     = "Az esemény most nincs véglegesítve, ezért most nem lehet válaszolni."
	autovalaszNotJon     = "Csak a résztvevők válaszolhatnak: előbb jelezz igent a véglegesített időpontra."
	autovalaszKiegeszito = "Az Autók közben ki lett kapcsolva."
)

// ertesitesText words a Kiegeszito notification. In a DM it names the
// Csoport too.
func ertesitesText(n gateway.KiegeszitoErtesites, inDM bool) string {
	var b strings.Builder
	fmt.Fprintf(&b, ertesitesFormat, n.Headline, escapeMarkdown(n.Title))
	if inDM {
		fmt.Fprintf(&b, csoportFormat, escapeMarkdown(n.CsoportName))
	}
	for _, line := range n.Lines {
		fmt.Fprintf(&b, ertesitesLineFormat, escapeMarkdown(line))
	}
	if n.Link != "" {
		fmt.Fprintf(&b, linkFormat, n.Link)
	}
	return truncate(b.String(), maxDMLength)
}

// renderErtesites lays out a Kiegeszito notification: its text, and the
// Autoigeny answer buttons if asked for.
func renderErtesites(n gateway.KiegeszitoErtesites, inDM bool) (*discordgo.MessageSend, error) {
	msg := &discordgo.MessageSend{
		Content:         ertesitesText(n, inDM),
		AllowedMentions: &discordgo.MessageAllowedMentions{},
		// The link is for clicking, not for a preview card.
		Flags: discordgo.MessageFlagsSuppressEmbeds,
	}
	if !n.AutoValasz {
		return msg, nil
	}
	igen, err := CustomID(autovalaszRoute, n.EsemenyID, autovalaszIgen)
	if err != nil {
		return nil, err
	}
	nem, err := CustomID(autovalaszRoute, n.EsemenyID, autovalaszNem)
	if err != nil {
		return nil, err
	}
	msg.Components = []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{
		discordgo.Button{Label: hozokAutotLabel, Style: discordgo.SuccessButton, CustomID: igen},
		discordgo.Button{Label: nemTudokLabel, Style: discordgo.SecondaryButton, CustomID: nem},
	}}}
	return msg, nil
}

// autovalaszButton records whether whoever pressed it can bring an Auto.
// It answers ephemerally; the core re-renders the Esemeny's messages.
func (r *Router) autovalaszButton(ctx context.Context, req Request) (Reply, error) {
	if len(req.Args) != 2 || (req.Args[1] != autovalaszIgen && req.Args[1] != autovalaszNem) {
		return ephemeral(unknownCommand), nil
	}
	hoz := req.Args[1] == autovalaszIgen
	err := r.app.SetAutovalasz(ctx, req.Felhasznalo.ID, req.Args[0], hoz)
	switch {
	case errors.Is(err, app.ErrNotFound):
		return ephemeral(autovalaszNotFound), nil
	case errors.Is(err, app.ErrClaimingClosed):
		return ephemeral(autovalaszNotNow), nil
	case errors.Is(err, app.ErrNotResztvevo):
		return ephemeral(autovalaszNotJon), nil
	case errors.Is(err, app.ErrKiegeszitoOff):
		return ephemeral(autovalaszKiegeszito), nil
	case err != nil:
		return Reply{}, err
	}
	if hoz {
		return ephemeral(autovalaszIgenDone), nil
	}
	return ephemeral(autovalaszNemDone), nil
}

// PostKiegeszitoErtesites implements gateway.DiscordMessenger.
func (m Messenger) PostKiegeszitoErtesites(ctx context.Context, channelID string, n gateway.KiegeszitoErtesites) error {
	msg, err := renderErtesites(n, false)
	if err != nil {
		return err
	}
	if _, err := m.Session.ChannelMessageSendComplex(channelID, msg, discordgo.WithContext(ctx)); err != nil {
		return fmt.Errorf("post kiegeszito ertesites: %w", err)
	}
	return nil
}

// SendKiegeszitoErtesitesDM implements gateway.DiscordMessenger.
func (m Messenger) SendKiegeszitoErtesitesDM(ctx context.Context, discordID string, n gateway.KiegeszitoErtesites) error {
	msg, err := renderErtesites(n, true)
	if err != nil {
		return err
	}
	ch, err := m.Session.UserChannelCreate(discordID, discordgo.WithContext(ctx))
	if err != nil {
		return fmt.Errorf("open dm channel: %w", err)
	}
	if _, err := m.Session.ChannelMessageSendComplex(ch.ID, msg, discordgo.WithContext(ctx)); err != nil {
		return fmt.Errorf("send kiegeszito ertesites dm: %w", err)
	}
	return nil
}
