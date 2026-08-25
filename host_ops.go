package urlnorm

import (
    "context"

    "github.com/LYH2263/go-urlnorm/internal/hostnorm"
    "github.com/LYH2263/go-urlnorm/internal/urlparse"
)

func (n *Normalizer) CanonicalHost(ctx context.Context, host string) (string, error) {
    if err := ctx.Err(); err != nil {
        return "", err
    }
    if err := n.checkOpen(); err != nil {
        return "", err
    }
    if host == "" {
        return "", ErrEmptyHost
    }
    parts, err := urlparse.Split("https://" + host)
    if err != nil {
        return "", ErrBadInput
    }
    canon := hostnorm.Canonical("https", parts.Host, parts.Port, n.opts.StripDefaultPort)
    return canon, nil
}

func (n *Normalizer) CompareHosts(a, b string) CompareResult {
    n.mu.Lock()
    n.stats.CompareTotal++
    n.mu.Unlock()
    ca := hostnorm.Lowercase(a)
    cb := hostnorm.Lowercase(b)
    eq := hostnorm.Compare(a, b) == 0
    return CompareResult{
        Equal:     eq,
        HostMatch: eq,
        Left:      ca,
        Right:     cb,
    }
}
