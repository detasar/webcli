package discovery

import "testing"

func TestParseURLSetSitemap(t *testing.T) {
	got := ParseSitemap([]byte(`<?xml version="1.0"?><urlset><url><loc>https://example.test/a</loc></url></urlset>`))
	if len(got) != 1 || got[0] != "https://example.test/a" {
		t.Fatalf("got %#v", got)
	}
}

func TestParseSitemapIndex(t *testing.T) {
	got := ParseSitemap([]byte(`<?xml version="1.0"?><sitemapindex><sitemap><loc>https://example.test/s.xml</loc></sitemap></sitemapindex>`))
	if len(got) != 1 || got[0] != "https://example.test/s.xml" {
		t.Fatalf("got %#v", got)
	}
}
