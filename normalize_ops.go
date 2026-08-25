package urlnorm

import (
    "context"
    "strings"

    "github.com/LYH2263/go-urlnorm/internal/sm"
    "github.com/LYH2263/go-urlnorm/internal/validate"
)

func (n *Normalizer) Normalize(ctx context.Context, raw string) (NormalizedURL, error) {
    if err := ctx.Err(); err != nil {
        return NormalizedURL{}, err
    }
    if err := n.checkOpen(); err != nil {
        return NormalizedURL{}, err
    }
    raw = strings.TrimSpace(raw)
    if err := validate.Raw(raw); err != nil {
        return NormalizedURL{}, ErrBadInput
    }
    if canon, ok := n.lookup(raw); ok {
        n.mu.Lock()
        n.stats.CacheHits++
        n.mu.Unlock()
        return NormalizedURL{Canonical: canon}, nil
    }
    c, err := sm.RunPipeline(raw, smConfig(n.opts))
    if err != nil {
        return NormalizedURL{}, ErrInvalidURL
    }
    out := ctxToNormalized(c)
    n.remember(raw, out.Canonical)
    n.mu.Lock()
    n.stats.NormalizedTotal++
    n.mu.Unlock()
    if n.audit != nil {
        n.audit.Printf("normalize raw=%q canon=%q phase=%s", raw, out.Canonical, c.Phase)
    }
    return out, nil
}

func (n *Normalizer) ParseURL(ctx context.Context, raw string) (ParsedURL, error) {
    if err := ctx.Err(); err != nil {
        return ParsedURL{}, err
    }
    if err := n.checkOpen(); err != nil {
        return ParsedURL{}, err
    }
    c, err := sm.RunPipeline(raw, smConfig(n.opts))
    if err != nil {
        return ParsedURL{}, ErrInvalidURL
    }
    return ctxToParsed(c), nil
}
