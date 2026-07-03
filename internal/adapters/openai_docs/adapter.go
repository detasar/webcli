package openai_docs

import (
	"html"
	"net/url"
	"regexp"
	"strings"

	"github.com/detasar/webcli/internal/core/site"
)

type Adapter struct{}

func New() Adapter { return Adapter{} }

func (Adapter) Manifest() site.Manifest {
	return site.Manifest{
		ID:                "openai-docs",
		Name:              "OpenAI Developers Documentation",
		BaseURLs:          []string{"https://developers.openai.com/api/docs"},
		AllowedHosts:      []string{"developers.openai.com", "platform.openai.com"},
		DefaultLocale:     "en",
		RobotsPolicy:      "respect-robots-fail-closed",
		SitemapStrategy:   "robots-sitemap",
		RateLimit:         "1rps",
		Namespaces:        []string{"api", "codex", "apps", "resources"},
		Kinds:             []string{"home", "guide", "reference", "concept", "changelog"},
		ContentSelectors:  []string{"main", "article", "h1", "h2", "meta[name=description]"},
		DenyPatterns:      denyPatterns(),
		DuplicatePatterns: []string{`[?#].*$`},
		LegalNotice:       "Use public documentation responsibly and respect source terms and robots policy.",
		SourceAttribution: "OpenAI Developers public documentation",
	}
}

func (a Adapter) Seeds() []site.Seed {
	return []site.Seed{
		seed("https://developers.openai.com/api/docs", "api/docs", "OpenAI API docs", site.PageKindHome, "api", "Landing page for OpenAI API guides and references.", 50),
		seed("https://developers.openai.com/api/docs/quickstart", "api/docs/quickstart", "API quickstart", site.PageKindGuide, "api", "Quickstart guide for making requests to the OpenAI API.", 40),
		seed("https://developers.openai.com/api/docs/guides/migrate-to-responses", "api/docs/guides/migrate-to-responses", "Migrate to Responses API", site.PageKindGuide, "api", "Guide material for adopting the Responses API.", 45),
		seed("https://developers.openai.com/api/docs/models", "api/docs/models", "Models", site.PageKindConcept, "api", "Model availability and capabilities documentation.", 35),
		seed("https://developers.openai.com/api/docs/guides/tools", "api/docs/guides/tools", "Using tools", site.PageKindGuide, "api", "Documentation for tool use and function calling patterns.", 35),
		seed("https://developers.openai.com/api/docs/guides/structured-outputs", "api/docs/guides/structured-outputs", "Structured outputs", site.PageKindGuide, "api", "Guide for schema-constrained model output.", 35),
		seed("https://developers.openai.com/codex", "codex", "Codex docs", site.PageKindHome, "codex", "Documentation for Codex workflows and coding agents.", 40),
		seed("https://developers.openai.com/codex/mcp", "codex/mcp", "Codex MCP", site.PageKindGuide, "codex", "Documentation related to MCP usage with Codex.", 30),
		seed("https://developers.openai.com/apps-sdk", "apps-sdk", "Apps SDK docs", site.PageKindHome, "apps", "Documentation for building Apps SDK integrations.", 30),
	}
}

func seed(rawURL, ref, title string, kind site.PageKind, namespace, snippet string, weight int) site.Seed {
	return site.Seed{
		URL:         rawURL,
		Ref:         ref,
		Title:       title,
		Kind:        kind,
		Namespace:   namespace,
		ContentType: "text/html",
		Snippet:     snippet,
		Metadata:    map[string]string{"adapter": "openai-docs"},
		Weight:      weight,
	}
}

func (a Adapter) Classify(rawURL string, body string) site.PageKind {
	path := pathOf(rawURL)
	switch {
	case strings.Contains(path, "reference"):
		return site.PageKindReference
	case strings.Contains(path, "changelog"):
		return site.PageKindChangelog
	case strings.Contains(path, "guide") || strings.Contains(path, "quickstart"):
		return site.PageKindGuide
	case path == "" || strings.HasSuffix(path, "/docs"):
		return site.PageKindHome
	default:
		return site.PageKindConcept
	}
}

func (a Adapter) Parse(rawURL string, body string) site.Document {
	manifest := a.Manifest()
	title := firstMatch(body, `<title[^>]*>(.*?)</title>`)
	if title == "" {
		title = firstMatch(body, `<h1[^>]*>(.*?)</h1>`)
	}
	description := firstMatch(body, `<meta[^>]+name=["']description["'][^>]+content=["']([^"']+)["']`)
	text := compact(stripTags(body))
	ref := site.RefFromURL(rawURL)
	doc := site.Document{
		Ref:         ref,
		URL:         rawURL,
		Title:       html.UnescapeString(compact(title)),
		Kind:        a.Classify(rawURL, body),
		Site:        manifest.ID,
		Namespace:   namespaceFromURL(rawURL),
		ContentType: "text/html",
		Snippet:     html.UnescapeString(compact(description)),
		Text:        text,
		Metadata: map[string]string{
			"source": "live_page",
		},
		Source: "page",
		Weight: 20,
	}
	if doc.Title == "" {
		doc.Title = ref
	}
	if doc.Snippet == "" && len(text) > 220 {
		doc.Snippet = text[:220]
	} else if doc.Snippet == "" {
		doc.Snippet = text
	}
	doc.NextActions = site.NextActions(doc)
	return doc
}

func (Adapter) AllowedHosts() []string {
	return []string{"developers.openai.com", "platform.openai.com"}
}

func (Adapter) DenyRules() []site.Rule {
	rules := make([]site.Rule, 0)
	for _, pattern := range denyPatterns() {
		rules = append(rules, site.Rule{Pattern: pattern, Reason: "private or dashboard path is outside public docs scope"})
	}
	return rules
}

func (Adapter) EvalQueries() []site.QueryCase {
	return []site.QueryCase{
		{Query: "responses api", ExpectedRefs: []string{"api/docs/guides/migrate-to-responses"}, Critical: true},
		{Query: "structured outputs", ExpectedRefs: []string{"api/docs/guides/structured-outputs"}, Critical: true},
		{Query: "codex mcp", ExpectedRefs: []string{"codex/mcp"}, Critical: false},
	}
}

func denyPatterns() []string {
	return []string{
		`/settings/`,
		`/api-keys/`,
		`/usage/`,
		`/assistants/`,
		`/threads/`,
		`/batches/`,
		`/evaluations/`,
		`/chat-completions/`,
		`/finetune/`,
		`/login`,
		`/auth`,
	}
}

func pathOf(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	return strings.Trim(parsed.Path, "/")
}

func namespaceFromURL(rawURL string) string {
	path := pathOf(rawURL)
	switch {
	case strings.HasPrefix(path, "codex"):
		return "codex"
	case strings.HasPrefix(path, "apps"):
		return "apps"
	default:
		return "api"
	}
}

func firstMatch(value string, expr string) string {
	re := regexp.MustCompile(`(?is)` + expr)
	match := re.FindStringSubmatch(value)
	if len(match) < 2 {
		return ""
	}
	return match[1]
}

func stripTags(value string) string {
	value = regexp.MustCompile(`(?is)<script.*?</script>`).ReplaceAllString(value, " ")
	value = regexp.MustCompile(`(?is)<style.*?</style>`).ReplaceAllString(value, " ")
	value = regexp.MustCompile(`(?s)<[^>]+>`).ReplaceAllString(value, " ")
	return html.UnescapeString(value)
}

func compact(value string) string {
	return strings.Join(strings.Fields(value), " ")
}
