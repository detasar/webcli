package policy

import (
	"testing"

	"github.com/detasar/webcli/internal/adapters/openai_docs"
)

func TestPolicyAllowedHostAndDenyRules(t *testing.T) {
	pol := New(openai_docs.New())
	if err := pol.Check("https://developers.openai.com/api/docs"); err != nil {
		t.Fatalf("allowed URL rejected: %v", err)
	}
	if err := pol.Check("https://developers.openai.com/settings/profile"); err == nil {
		t.Fatalf("settings URL unexpectedly allowed")
	}
	if err := pol.Check("https://example.com/docs"); err == nil {
		t.Fatalf("external host unexpectedly allowed")
	}
}

func TestRobotsParser(t *testing.T) {
	robots := ParseRobots("Sitemap: https://example.test/sitemap.xml\nUser-agent: *\nDisallow: /private/\nAllow: /private/public/\n")
	if len(robots.Sitemaps) != 1 {
		t.Fatalf("sitemaps = %#v", robots.Sitemaps)
	}
	if robots.Allowed("/private/secret") {
		t.Fatalf("private path unexpectedly allowed")
	}
	if !robots.Allowed("/private/public/page") {
		t.Fatalf("allow override did not win")
	}
}
