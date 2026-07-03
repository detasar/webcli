package site

import (
	"net/url"
	"strings"
)

func RefFromURL(rawURL string) string {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return ""
	}
	ref := strings.Trim(parsed.EscapedPath(), "/")
	ref = strings.TrimSuffix(ref, ".html")
	if ref == "" {
		ref = "home"
	}
	return strings.ToLower(ref)
}

func NormalizeRef(ref string) string {
	ref = strings.TrimSpace(ref)
	if strings.HasPrefix(ref, "http://") || strings.HasPrefix(ref, "https://") {
		return RefFromURL(ref)
	}
	ref = strings.TrimPrefix(ref, "/")
	ref = strings.TrimSuffix(ref, ".html")
	if ref == "" {
		return "home"
	}
	return strings.ToLower(ref)
}
