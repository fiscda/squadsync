package bot

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/bwmarrin/discordgo"

	"squadsync-be/internal/app"
	"squadsync-be/internal/domain"
)

// The /zene command adds a Dal to an Esemeny's Lejatszasi lista, exactly as
// the web does. Its esemeny option autocompletes over the Esemenyek the
// caller can add to; it may be left out when there is only one. Reading the
// track from Spotify may take a moment, so the reply is deferred.
const (
	zeneCommandName   = "zene"
	zeneLinkOption    = "link"
	zeneEsemenyOption = "esemeny"
)

// Replies of /zene.
const (
	zeneAdded          = "Hozzáadva: %s"
	zeneNoEsemeny      = "Nincs olyan eseményed, amelynek a lejátszási listájára tehetnél dalt: ehhez véglegesített esemény kell, ahol résztvevő vagy, és be van kapcsolva a Lejátszási lista."
	zeneChoose         = "Több eseményed lejátszási listájára is tehetsz dalt: válaszd ki az eseményt a listából."
	zeneNotFound       = "Nem találom ezt az eseményt. Válassz a listából."
	zeneOff            = "Ennél az eseménynél nincs bekapcsolva a Lejátszási lista."
	zeneBadLink        = "Ez nem Spotify dal link. Másold be a dal linkjét (https://open.spotify.com/track/…) vagy URI-ját (spotify:track:…)."
	zeneNoSuchTrack    = "Ilyen dalt nem talál a Spotify. Ellenőrizd a linket."
	zeneDuplicate      = "Ez a dal már rajta van a listán."
	zeneClosed         = "Dalt csak véglegesített vagy lezajlott eseményhez lehet hozzáadni."
	zeneNotResztvevo   = "Dalt csak a résztvevők adhatnak hozzá: mondj igent a végleges időpontra."
	zeneNotConfigured  = "A Spotify nincs beállítva, ezért most nem lehet dalt hozzáadni."
	zeneFull           = "A lista megtelt, több dal nem fér rá."
	maxZeneChoiceTitle = 60
)

func (r *Router) zeneCommand() Command {
	return Command{
		Definition: &discordgo.ApplicationCommand{
			Name:        zeneCommandName,
			Description: "Dal hozzáadása egy esemény lejátszási listájához.",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        zeneLinkOption,
					Description: "A dal Spotify linkje (https://open.spotify.com/track/…)",
					Required:    true,
				},
				{
					Type:         discordgo.ApplicationCommandOptionString,
					Name:         zeneEsemenyOption,
					Description:  "Az esemény (ha csak egy van, elhagyható)",
					Required:     false,
					Autocomplete: true,
				},
			},
		},
		Run:          r.addZene,
		Autocomplete: r.zeneEsemenyChoices,
	}
}

// zeneChoiceName is how an Esemeny shows in the autocomplete.
func zeneChoiceName(e app.LejatszasiListaEsemeny) string {
	return truncate(truncate(e.Title, maxZeneChoiceTitle)+" ("+e.CsoportName+")", maxChoiceNameLength)
}

// zeneEsemenyChoices offers the Esemenyek the caller can add a Dal to,
// filtered by what they've typed so far.
func (r *Router) zeneEsemenyChoices(ctx context.Context, req Request) (Reply, error) {
	typed := strings.ToLower(strings.TrimSpace(optionValue(req.Interaction.ApplicationCommandData().Options, zeneEsemenyOption)))
	list, err := r.app.LejatszasiListaEsemenyek(ctx, req.Felhasznalo.ID)
	if err != nil {
		return Reply{}, err
	}
	var choices []*discordgo.ApplicationCommandOptionChoice
	for _, e := range list {
		if len(choices) == maxChoices {
			break
		}
		name := zeneChoiceName(e)
		if strings.Contains(strings.ToLower(name), typed) {
			choices = append(choices, &discordgo.ApplicationCommandOptionChoice{Name: name, Value: e.ID})
		}
	}
	return autocomplete(choices), nil
}

// addZene answers /zene: it picks the Esemeny, then adds the Dal in a
// deferred reply.
func (r *Router) addZene(ctx context.Context, req Request) (Reply, error) {
	options := req.Interaction.ApplicationCommandData().Options
	link := optionValue(options, zeneLinkOption)
	esemenyID := optionValue(options, zeneEsemenyOption)
	if _, err := app.ParseSpotifyTrack(link); err != nil {
		return ephemeral(zeneBadLink), nil
	}
	if esemenyID == "" {
		list, err := r.app.LejatszasiListaEsemenyek(ctx, req.Felhasznalo.ID)
		if err != nil {
			return Reply{}, err
		}
		switch len(list) {
		case 0:
			return ephemeral(zeneNoEsemeny), nil
		case 1:
			esemenyID = list[0].ID
		default:
			return ephemeral(zeneChoose), nil
		}
	}
	felhasznaloID := req.Felhasznalo.ID
	return deferMessage(true, func(ctx context.Context) (*discordgo.WebhookEdit, error) {
		msg, err := zeneReply(r.app.AddDal(ctx, felhasznaloID, esemenyID, link))
		if err != nil {
			return nil, err
		}
		return &discordgo.WebhookEdit{Content: &msg, AllowedMentions: &discordgo.MessageAllowedMentions{}}, nil
	}), nil
}

// zeneReply words the result of adding a Dal.
func zeneReply(d domain.Dal, err error) (string, error) {
	switch {
	case err == nil:
	case errors.Is(err, app.ErrNotFound):
		return zeneNotFound, nil
	case errors.Is(err, app.ErrKiegeszitoOff):
		return zeneOff, nil
	case errors.Is(err, app.ErrDalLink):
		return zeneBadLink, nil
	case errors.Is(err, app.ErrDalNotFound):
		return zeneNoSuchTrack, nil
	case errors.Is(err, app.ErrDalDuplicate):
		return zeneDuplicate, nil
	case errors.Is(err, app.ErrDalClosed):
		return zeneClosed, nil
	case errors.Is(err, app.ErrNotResztvevo):
		return zeneNotResztvevo, nil
	case errors.Is(err, app.ErrSpotifyNotConfigured):
		return zeneNotConfigured, nil
	case errors.Is(err, app.ErrTooManyDalok):
		return zeneFull, nil
	default:
		return "", err
	}
	name := "<" + d.SpotifyURL() + ">"
	if d.Cim != "" {
		name = "**" + escapeMarkdown(d.Cim) + "**"
		if d.Eloadok != "" {
			name += " – " + escapeMarkdown(d.Eloadok)
		}
	}
	return fmt.Sprintf(zeneAdded, name), nil
}
