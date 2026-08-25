package urlnorm

import (
    "github.com/LYH2263/go-urlnorm/internal/sm"
)

func smConfig(o Options) sm.Config {
    return sm.Config{
        DefaultScheme:    "https",
        LowercaseHost:    o.LowercaseHost,
        SortQuery:        o.SortQuery,
        StripDefaultPort: o.StripDefaultPort,
        RemoveFragment:   o.RemoveFragment,
        CollapsePath:     o.CollapsePath,
    }
}

func ctxToParsed(c *sm.Context) ParsedURL {
    return ParsedURL{
        Scheme:   c.Scheme,
        Host:     c.Host,
        Port:     c.Port,
        Path:     c.Path,
        RawQuery: c.QueryEnc,
        Query:    c.Query,
        Fragment: c.Fragment,
    }
}

func ctxToNormalized(c *sm.Context) NormalizedURL {
    return NormalizedURL{
        Canonical: c.Canonical,
        Scheme:    c.Scheme,
        Host:      c.Host,
        Path:      c.Path,
        Query:     c.QueryEnc,
        Fragment:  c.Fragment,
    }
}
