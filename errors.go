package urlnorm

import "errors"

var (
    ErrClosed    = errors.New("urlnorm: normalizer closed")
    ErrBadInput  = errors.New("urlnorm: bad input")
    ErrInvalidURL = errors.New("urlnorm: invalid url")
    ErrEmptyHost = errors.New("urlnorm: empty host")
)
