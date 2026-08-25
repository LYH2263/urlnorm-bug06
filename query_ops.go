package urlnorm

import (
    "context"

    "github.com/LYH2263/go-urlnorm/internal/querysort"
)

func (n *Normalizer) SortQuery(ctx context.Context, rawQuery string) (string, error) {
    if err := ctx.Err(); err != nil {
        return "", err
    }
    if err := n.checkOpen(); err != nil {
        return "", err
    }
    kv, err := querysort.ParseQuery(rawQuery)
    if err != nil {
        return "", ErrBadInput
    }
    if n.opts.SortQuery {
        return querysort.EncodeSorted(kv), nil
    }
    return rawQuery, nil
}
