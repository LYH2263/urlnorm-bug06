package urlnorm

import (
    "context"
)

func (n *Normalizer) SameResource(ctx context.Context, a, b string) (bool, error) {
    if err := ctx.Err(); err != nil {
        return false, err
    }
    if err := n.checkOpen(); err != nil {
        return false, err
    }
    na, err := n.Normalize(ctx, a)
    if err != nil {
        return false, err
    }
    nb, err := n.Normalize(ctx, b)
    if err != nil {
        return false, err
    }
    same := na.Canonical == nb.Canonical
    n.mu.Lock()
    n.stats.CompareTotal++
    n.mu.Unlock()
    if n.audit != nil {
        n.audit.Printf("same_resource a=%q b=%q same=%v", a, b, same)
    }
    return same, nil
}
