package sitesearch_test

import (
	"context"
	"testing"

	"github.com/seedpilot/seedpilot/internal/sitesearch"
)

func TestNewSearcherWithCookieUsesLiteralWithoutEnv(t *testing.T) {
	cfg, _ := newTestSite(t, fixtureHTML, "")
	s, err := sitesearch.NewSearcherWithCookie(cfg, "uid=1; pass=abc", nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Search(context.Background(), "ubuntu")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("results=%d", len(got))
	}
}

func TestPlainCookiePreferredOverSecretRef(t *testing.T) {
	cfg, _ := newTestSite(t, fixtureHTML, "")
	cfg.Cookie = "SEEDPILOT_DEFINITELY_UNSET_COOKIE_ENV"
	cfg.PlainCookie = "uid=1; pass=abc"
	s, err := sitesearch.NewSearcher(cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Search(context.Background(), "ubuntu"); err != nil {
		t.Fatal(err)
	}
}

func TestNewSearcherStillFailsOnUnresolvableSecretRef(t *testing.T) {
	cfg, _ := newTestSite(t, fixtureHTML, "")
	cfg.Cookie = "SEEDPILOT_DEFINITELY_UNSET_COOKIE_ENV"
	if _, err := sitesearch.NewSearcher(cfg, nil); err == nil {
		t.Fatal("expected error for unresolvable secret ref without plain cookie")
	}
}
