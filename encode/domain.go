package encode

import (
	"context"
	"fmt"
	"strings"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/any-cli/kit/errs"
)

// domain.go exposes encode as a kit Domain: a driver that a multi-domain
// host (ant) enables with a single blank import,
//
//	import _ "github.com/tamnd/encode-cli/encode"
//
// exactly as a database/sql program enables a driver with `import _
// "github.com/lib/pq"`. The init below registers it; the host then
// dereferences encode:// URIs by routing to the operations Register installs.
// The same Domain also builds the standalone encode binary (see cli.NewApp),
// so the binary and a host share one source of truth.
func init() { kit.Register(Domain{}) }

// Domain is the ENCODE driver. It carries no state; the per-run client is
// built by the factory Register hands kit.
type Domain struct{}

// Info describes the scheme, the hostnames a pasted link is matched against,
// and the identity reused for the binary's help and version.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme: "encode",
		Hosts:  []string{Host},
		Identity: kit.Identity{
			Binary: "encode",
			Short:  "A command line for the ENCODE Project.",
			Long: `A command line for the ENCODE Project.

encode reads public data from the ENCODE (Encyclopedia of DNA Elements)
portal, which archives 28,000+ experiments and 1.6M+ genomics files funded
by the NIH. No API key required. Output pipes cleanly into the rest of your
tools.`,
			Site: "https://" + Host,
			Repo: "https://github.com/tamnd/encode-cli",
		},
	}
}

// Register installs the client factory and every operation onto app.
func (Domain) Register(app *kit.App) {
	app.SetClient(newClient)

	kit.Handle(app, kit.OpMeta{Name: "experiments", Group: "read", List: true,
		Summary: "List ENCODE experiments (--assay, --status, --limit)",
	}, listExperiments)

	kit.Handle(app, kit.OpMeta{Name: "files", Group: "read", List: true,
		Summary: "List ENCODE files (--type, --limit)",
	}, listFiles)

	kit.Handle(app, kit.OpMeta{Name: "experiment", Group: "read", Single: true,
		Summary:  "Get a single experiment by ENCSR accession",
		URIType:  "experiment",
		Resolver: true,
		Args:     []kit.Arg{{Name: "accession", Help: "ENCSR accession (e.g. ENCSR961MEG)"}},
	}, getExperiment)
}

// newClient builds the ENCODE client from the host-resolved config.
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

type experimentsInput struct {
	Assay  string  `kit:"flag"         help:"filter by assay type (e.g. Hi-C, ChIP-seq)"`
	Status string  `kit:"flag"         help:"filter by release status (e.g. released, in progress)"`
	Limit  int     `kit:"flag,inherit" help:"max results"`
	Client *Client `kit:"inject"`
}

type filesInput struct {
	Type   string  `kit:"flag"         help:"filter by file type (e.g. bam, fastq, bigwig)"`
	Limit  int     `kit:"flag,inherit" help:"max results"`
	Client *Client `kit:"inject"`
}

type experimentInput struct {
	Accession string  `kit:"arg"    help:"ENCSR accession (e.g. ENCSR961MEG)"`
	Client    *Client `kit:"inject"`
}

// --- handlers ---

func listExperiments(ctx context.Context, in experimentsInput, emit func(*Experiment) error) error {
	limit := in.Limit
	if limit <= 0 {
		limit = 25
	}
	exps, _, err := in.Client.SearchExperiments(ctx, in.Assay, in.Status, limit)
	if err != nil {
		return err
	}
	for _, e := range exps {
		if err := emit(e); err != nil {
			return err
		}
	}
	return nil
}

func listFiles(ctx context.Context, in filesInput, emit func(*File) error) error {
	limit := in.Limit
	if limit <= 0 {
		limit = 25
	}
	files, _, err := in.Client.SearchFiles(ctx, in.Type, limit)
	if err != nil {
		return err
	}
	for _, f := range files {
		if err := emit(f); err != nil {
			return err
		}
	}
	return nil
}

func getExperiment(ctx context.Context, in experimentInput, emit func(*Experiment) error) error {
	e, err := in.Client.GetExperiment(ctx, in.Accession)
	if err != nil {
		return err
	}
	return emit(e)
}

// Classify turns any accepted input into the canonical (type, id).
// Any non-empty string maps to ("experiment", input).
func (Domain) Classify(input string) (string, string, error) {
	s := strings.TrimSpace(input)
	if s == "" {
		return "", "", errs.Usage("empty ENCODE reference")
	}
	return "experiment", s, nil
}

// Locate is the inverse: the live https URL for a (type, id).
func (Domain) Locate(t, id string) (string, error) {
	switch t {
	case "experiment":
		return fmt.Sprintf("https://%s/%s/", Host, id), nil
	default:
		return "", errs.Usage("encode has no resource type %q", t)
	}
}
