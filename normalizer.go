package urlnorm

import (
    "sync"

    "github.com/LYH2263/go-urlnorm/internal/audit"
)

type Normalizer struct {
    opts     Options
    audit    *audit.Logger
    mu       sync.RWMutex
    closed   bool
    stats    Stats
    cache    map[string]string
}

func New(opts Options) (*Normalizer, error) {
    o := opts.withDefaults()
    n := &Normalizer{
        opts:  o,
        cache: make(map[string]string, o.MaxCache),
    }
    if o.AuditPath != "" {
        lg, err := audit.Open(o.AuditPath)
        if err != nil {
            return nil, err
        }
        n.audit = lg
    }
    return n, nil
}

func (n *Normalizer) Close() error {
    n.mu.Lock()
    defer n.mu.Unlock()
    n.closed = true
    if n.audit != nil {
        return n.audit.Close()
    }
    return nil
}

func (n *Normalizer) checkOpen() error {
    n.mu.RLock()
    defer n.mu.RUnlock()
    if n.closed {
        return ErrClosed
    }
    return nil
}

func (n *Normalizer) remember(raw, canon string) {
    if len(n.cache) >= n.opts.MaxCache {
        for k := range n.cache {
            delete(n.cache, k)
            break
        }
    }
    n.cache[raw] = canon
}

func (n *Normalizer) lookup(raw string) (string, bool) {
    c, ok := n.cache[raw]
    return c, ok
}
