package site

type PageKind string

const (
	PageKindHome      PageKind = "home"
	PageKindGuide     PageKind = "guide"
	PageKindReference PageKind = "reference"
	PageKindConcept   PageKind = "concept"
	PageKindChangelog PageKind = "changelog"
	PageKindUnknown   PageKind = "unknown"
)

type Manifest struct {
	ID                string   `json:"id"`
	Name              string   `json:"name"`
	BaseURLs          []string `json:"base_urls"`
	AllowedHosts      []string `json:"allowed_hosts"`
	DefaultLocale     string   `json:"default_locale"`
	RobotsPolicy      string   `json:"robots_policy"`
	SitemapStrategy   string   `json:"sitemap_strategy"`
	RateLimit         string   `json:"rate_limit"`
	Namespaces        []string `json:"namespaces"`
	Kinds             []string `json:"kinds"`
	ContentSelectors  []string `json:"content_selectors"`
	DenyPatterns      []string `json:"deny_patterns"`
	DuplicatePatterns []string `json:"duplicate_patterns"`
	LegalNotice       string   `json:"legal_notice"`
	SourceAttribution string   `json:"source_attribution"`
}

type Seed struct {
	URL         string            `json:"url"`
	Ref         string            `json:"ref"`
	Title       string            `json:"title"`
	Kind        PageKind          `json:"kind"`
	Namespace   string            `json:"namespace"`
	ContentType string            `json:"content_type"`
	Snippet     string            `json:"snippet"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	Weight      int               `json:"weight"`
}

type Document struct {
	Ref         string            `json:"ref"`
	URL         string            `json:"url"`
	Title       string            `json:"title"`
	Kind        PageKind          `json:"kind"`
	Site        string            `json:"site"`
	Namespace   string            `json:"namespace"`
	ContentType string            `json:"content_type"`
	Snippet     string            `json:"snippet"`
	Text        string            `json:"text,omitempty"`
	Metadata    map[string]string `json:"metadata"`
	Source      string            `json:"source"`
	NextActions []string          `json:"next_actions"`
	Weight      int               `json:"weight"`
}

type Rule struct {
	Pattern string `json:"pattern"`
	Reason  string `json:"reason"`
}

type QueryCase struct {
	Query        string   `json:"query"`
	ExpectedRefs []string `json:"expected_refs"`
	Critical     bool     `json:"critical"`
}

// Adapter is the only site-specific contract in webcli.
//
// A new website integration should keep all host policy, deny rules, parsing,
// seeds, and eval queries inside its adapter package. The core packages should
// not learn site-specific URLs or HTML structure.
type Adapter interface {
	Manifest() Manifest
	Seeds() []Seed
	Classify(rawURL string, html string) PageKind
	Parse(rawURL string, html string) Document
	AllowedHosts() []string
	DenyRules() []Rule
	EvalQueries() []QueryCase
}

func DocumentFromSeed(adapter Adapter, seed Seed) Document {
	manifest := adapter.Manifest()
	ref := seed.Ref
	if ref == "" {
		ref = RefFromURL(seed.URL)
	}
	doc := Document{
		Ref:         ref,
		URL:         seed.URL,
		Title:       seed.Title,
		Kind:        seed.Kind,
		Site:        manifest.ID,
		Namespace:   seed.Namespace,
		ContentType: seed.ContentType,
		Snippet:     seed.Snippet,
		Metadata:    seed.Metadata,
		Source:      "seed",
		Weight:      seed.Weight,
	}
	if doc.Metadata == nil {
		doc.Metadata = map[string]string{}
	}
	doc.NextActions = NextActions(doc)
	return doc
}

func NextActions(doc Document) []string {
	if doc.Ref == "" {
		return nil
	}
	return []string{
		"webcli show --site " + doc.Site + " " + doc.Ref + " --json",
		"webcli export --site " + doc.Site + " --ref " + doc.Ref + " --jsonl",
		"webcli snapshot --site " + doc.Site + " --jsonl",
	}
}
