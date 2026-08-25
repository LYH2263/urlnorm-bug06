package urlnorm_test

import (
	"context"
	"strings"
	"testing"
)

func TestBug06_DefaultSchemeHTTPS(t *testing.T) {
	n := newNorm(t)
	out, err := n.Normalize(context.Background(), "example.com/path")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out.Canonical, "https://") {
		t.Fatalf("want https default: %q", out.Canonical)
	}
}
