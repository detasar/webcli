package policy

import (
	"net/url"
	"regexp"
	"strings"

	"github.com/detasar/webcli/internal/core/site"
)

type Policy struct {
	AllowedHosts map[string]bool
	Deny         []site.Rule
}

func New(adapter site.Adapter) Policy {
	hosts := map[string]bool{}
	for _, host := range adapter.AllowedHosts() {
		hosts[strings.ToLower(host)] = true
	}
	return Policy{AllowedHosts: hosts, Deny: adapter.DenyRules()}
}

func (p Policy) Check(rawURL string) error {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return NewError("INVALID_URL", "URL must be absolute")
	}
	if parsed.Scheme != "https" {
		return NewError("URL_DISALLOWED", "only https URLs are allowed")
	}
	if !p.AllowedHosts[strings.ToLower(parsed.Hostname())] {
		return NewError("URL_DISALLOWED", "host is not allowed")
	}
	canonical := parsed.String()
	for _, rule := range p.Deny {
		if rule.Pattern == "" {
			continue
		}
		matched, _ := regexp.MatchString(rule.Pattern, canonical)
		if matched {
			return NewError("URL_DENIED", rule.Reason)
		}
	}
	return nil
}

type Error struct {
	Code    string
	Message string
}

func (e Error) Error() string { return e.Code + ": " + e.Message }

func NewError(code string, message string) Error {
	return Error{Code: code, Message: message}
}
