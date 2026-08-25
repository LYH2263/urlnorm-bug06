package urlnorm_test

import (
	"testing"

	un "github.com/LYH2263/go-urlnorm"
)

func newNorm(t *testing.T) *un.Normalizer {
	t.Helper()
	n, err := un.New(un.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = n.Close() })
	return n
}

func newNormOpts(t *testing.T, o un.Options) *un.Normalizer {
	t.Helper()
	n, err := un.New(o)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = n.Close() })
	return n
}
