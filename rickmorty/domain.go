package rickmorty

import (
	"context"
	"time"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/any-cli/kit/errs"
)

// domain.go exposes rickmorty as a kit Domain driver.
//
// A multi-domain host (ant) enables it with a single blank import:
//
//	import _ "github.com/tamnd/rickmorty-cli/rickmorty"
//
// The same Domain also builds the standalone rickmorty binary (see cli.NewApp).
func init() { kit.Register(Domain{}) }

// Domain is the rickmorty driver.
type Domain struct{}

// Info describes the scheme, the hostnames a pasted link is matched against,
// and the identity reused for the binary's help and version.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme: "rickmorty",
		Hosts:  []string{Host},
		Identity: kit.Identity{
			Binary: "rickmorty",
			Short:  "Rick and Morty characters, episodes, and locations",
			Long: `rickmorty fetches public data from the Rick and Morty API
at rickandmortyapi.com. No API key or authentication required.`,
			Site: Host,
			Repo: "https://github.com/tamnd/rickmorty-cli",
		},
	}
}

// Register installs the client factory and every operation onto app.
func (Domain) Register(app *kit.App) {
	app.SetClient(newClient)

	// characters: list Rick and Morty characters
	kit.Handle(app, kit.OpMeta{
		Name:    "characters",
		Group:   "read",
		List:    true,
		Summary: "List Rick and Morty characters",
	}, charactersOp)

	// episodes: list Rick and Morty episodes
	kit.Handle(app, kit.OpMeta{
		Name:    "episodes",
		Group:   "read",
		List:    true,
		Summary: "List Rick and Morty episodes",
	}, episodesOp)

	// locations: list Rick and Morty locations
	kit.Handle(app, kit.OpMeta{
		Name:    "locations",
		Group:   "read",
		List:    true,
		Summary: "List Rick and Morty locations",
	}, locationsOp)
}

// newClient builds the client from the host-resolved config.
func newClient(_ context.Context, cfg kit.Config) (any, error) {
	c := DefaultConfig()
	if cfg.UserAgent != "" {
		c.UserAgent = cfg.UserAgent
	}
	if cfg.Rate > 0 {
		c.Rate = cfg.Rate
	}
	if cfg.Retries > 0 {
		c.Retries = cfg.Retries
	}
	if cfg.Timeout > 0 {
		c.Timeout = cfg.Timeout
	}
	return NewClient(c), nil
}

// --- inputs ---

type charactersInput struct {
	Name   string        `kit:"flag" help:"filter by character name (partial match)"`
	Status string        `kit:"flag" help:"filter by status: alive, dead, or unknown"`
	Limit  int           `kit:"flag,inherit" help:"max results"`
	Delay  time.Duration `kit:"flag,inherit" help:"minimum spacing between requests"`
	Client *Client       `kit:"inject"`
}

type episodesInput struct {
	Limit  int           `kit:"flag,inherit" help:"max results"`
	Delay  time.Duration `kit:"flag,inherit" help:"minimum spacing between requests"`
	Client *Client       `kit:"inject"`
}

type locationsInput struct {
	Limit  int           `kit:"flag,inherit" help:"max results"`
	Delay  time.Duration `kit:"flag,inherit" help:"minimum spacing between requests"`
	Client *Client       `kit:"inject"`
}

// --- handlers ---

func charactersOp(ctx context.Context, in charactersInput, emit func(Character) error) error {
	limit := in.Limit
	if limit <= 0 {
		limit = 20
	}
	items, err := in.Client.Characters(ctx, in.Name, in.Status, limit)
	if err != nil {
		return mapErr(err)
	}
	for _, item := range items {
		if err := emit(item); err != nil {
			return err
		}
	}
	return nil
}

func episodesOp(ctx context.Context, in episodesInput, emit func(Episode) error) error {
	limit := in.Limit
	if limit <= 0 {
		limit = 20
	}
	items, err := in.Client.Episodes(ctx, limit)
	if err != nil {
		return mapErr(err)
	}
	for _, item := range items {
		if err := emit(item); err != nil {
			return err
		}
	}
	return nil
}

func locationsOp(ctx context.Context, in locationsInput, emit func(Location) error) error {
	limit := in.Limit
	if limit <= 0 {
		limit = 20
	}
	items, err := in.Client.Locations(ctx, limit)
	if err != nil {
		return mapErr(err)
	}
	for _, item := range items {
		if err := emit(item); err != nil {
			return err
		}
	}
	return nil
}

// --- Resolver ---

// Classify turns an input into the canonical (type, id).
func (Domain) Classify(input string) (uriType, id string, err error) {
	if input == "" {
		return "", "", errs.Usage("empty rickmorty reference")
	}
	return "characters", input, nil
}

// Locate returns the live https URL for a (type, id).
func (Domain) Locate(uriType, id string) (string, error) {
	switch uriType {
	case "characters":
		return "https://rickandmortyapi.com/api/character/" + id, nil
	case "episodes":
		return "https://rickandmortyapi.com/api/episode/" + id, nil
	case "locations":
		return "https://rickandmortyapi.com/api/location/" + id, nil
	default:
		return "", errs.Usage("rickmorty has no resource type %q", uriType)
	}
}

// mapErr converts a library error into the kit error kind.
func mapErr(err error) error {
	return err
}
