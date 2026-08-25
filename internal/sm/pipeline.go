package sm

import (
	"strings"

	"github.com/LYH2263/go-urlnorm/internal/hostnorm"
	"github.com/LYH2263/go-urlnorm/internal/querysort"
	"github.com/LYH2263/go-urlnorm/internal/urlparse"
	"github.com/LYH2263/go-urlnorm/internal/validate"
)

type Config struct {
	DefaultScheme    string
	LowercaseHost    bool
	SortQuery        bool
	StripDefaultPort bool
	RemoveFragment   bool
	CollapsePath     bool
}

func RunPipeline(raw string, cfg Config) (*Context, error) {
	ctx := NewContext(raw)
	if err := validate.Raw(raw); err != nil {
		return ctx, err
	}
	ensured := strings.TrimSpace(raw)
	ensured = urlparse.EnsureScheme(ensured, cfg.DefaultScheme)
	parts, err := urlparse.Split(ensured)
	if err != nil {
		return ctx, err
	}
	ctx.Scheme = parts.Scheme
	ctx.Host = parts.Host
	ctx.Port = parts.Port
	ctx.Path = parts.Path
	ctx.Fragment = parts.Fragment
	ctx.Advance(PhaseParsed)

	if cfg.LowercaseHost {
		ctx.Host = hostnorm.Lowercase(ctx.Host)
	}
	ctx.Port = hostnorm.NormalizePort(ctx.Scheme, ctx.Port, cfg.StripDefaultPort)
	ctx.Advance(PhaseHostNorm)

	kv, err := querysort.ParseQuery(parts.RawQuery)
	if err != nil {
		return ctx, err
	}
	ctx.Query = kv
	if cfg.SortQuery {
		ctx.QueryEnc = querysort.EncodeSorted(kv)
	} else {
		ctx.QueryEnc = parts.RawQuery
	}
	ctx.Advance(PhaseQuerySorted)

	if err := validate.URL(validate.URLInput{
		Scheme: ctx.Scheme,
		Host:   ctx.Host,
		Path:   ctx.Path,
	}); err != nil {
		return ctx, err
	}
	ctx.Advance(PhaseValidated)

	hostCanon := hostnorm.Canonical(ctx.Scheme, ctx.Host, ctx.Port, cfg.StripDefaultPort)
	path := ctx.Path
	if cfg.CollapsePath {
		segs := urlparse.PathSegments(path)
		path = urlparse.RebuildPath(segs, strings.HasSuffix(ctx.Path, "/") && path != "")
	}
	if path == "" {
		path = "/"
	}
	var b strings.Builder
	b.WriteString(ctx.Scheme)
	b.WriteString("://")
	b.WriteString(hostCanon)
	b.WriteString(path)
	if ctx.QueryEnc != "" {
		b.WriteByte('?')
		b.WriteString(ctx.QueryEnc)
	}
	if !cfg.RemoveFragment && ctx.Fragment != "" {
		b.WriteByte('#')
		b.WriteString(ctx.Fragment)
	}
	ctx.Canonical = b.String()
	ctx.Advance(PhaseCanonical)
	return ctx, nil
}
