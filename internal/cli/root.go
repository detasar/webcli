package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/detasar/webcli/internal/adapters/openai_docs"
	"github.com/detasar/webcli/internal/core/cache"
	"github.com/detasar/webcli/internal/core/connector"
	"github.com/detasar/webcli/internal/core/discovery"
	"github.com/detasar/webcli/internal/core/export"
	"github.com/detasar/webcli/internal/core/fetch"
	"github.com/detasar/webcli/internal/core/index"
	"github.com/detasar/webcli/internal/core/policy"
	coreschema "github.com/detasar/webcli/internal/core/schema"
	"github.com/detasar/webcli/internal/core/site"
	"github.com/spf13/cobra"
)

type options struct {
	siteID   string
	cacheDir string
	format   string
	limit    int
}

type appError struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
	Status  int            `json:"-"`
}

func (e appError) Error() string { return e.Message }

type errorEnvelope struct {
	Error appError `json:"error"`
}

func Execute(args []string, stdout io.Writer, stderr io.Writer) int {
	opts := &options{siteID: "openai-docs", format: "json", limit: 20}
	registry := site.NewRegistry(openai_docs.New())
	root := newRootCommand(opts, registry, stdout)
	root.SetArgs(args)
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.SilenceUsage = true
	root.SilenceErrors = true
	if err := root.Execute(); err != nil {
		status := 1
		var app appError
		if errors.As(err, &app) {
			status = app.Status
		} else if mapped, ok := mapKnownError(err); ok {
			app = mapped
			status = mapped.Status
		} else {
			app = appError{Code: "RUNTIME_ERROR", Message: err.Error(), Status: status}
		}
		_ = writeJSON(stderr, errorEnvelope{Error: app})
		return status
	}
	return 0
}

func newRootCommand(opts *options, registry site.Registry, stdout io.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "webcli",
		Short: "Turn public websites into agent-ready CLIs",
	}
	cmd.PersistentFlags().StringVar(&opts.siteID, "site", "openai-docs", "site adapter id")
	cmd.PersistentFlags().StringVar(&opts.cacheDir, "cache-dir", "", "cache directory override")
	cmd.PersistentFlags().StringVar(&opts.format, "output", "json", "output format: json or jsonl")
	cmd.PersistentFlags().Bool("json", false, "write JSON output")
	cmd.PersistentFlags().Bool("jsonl", false, "write JSON Lines output")
	cmd.PersistentFlags().IntVar(&opts.limit, "limit", 20, "result limit")
	cmd.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		if changed, _ := cmd.Flags().GetBool("json"); changed {
			opts.format = "json"
		}
		if changed, _ := cmd.Flags().GetBool("jsonl"); changed {
			opts.format = "jsonl"
		}
		if opts.cacheDir == "" {
			opts.cacheDir = cache.DefaultRoot()
		}
		return nil
	}
	cmd.AddCommand(
		newVersionCommand(stdout),
		newDoctorCommand(opts, registry, stdout),
		newConnectorCommand(opts, registry, stdout),
		newSchemaCommand(stdout),
		newSyncCommand(opts, registry, stdout),
		newSearchCommand(opts, registry, stdout),
		newShowCommand(opts, registry, stdout),
		newSnapshotCommand(opts, registry, stdout),
		newExportCommand(opts, registry, stdout),
		newBrowseCommand(opts, registry, stdout),
		newTreeCommand(opts, registry, stdout),
		newEvalCommand(opts, registry, stdout),
	)
	return cmd
}

func newConnectorCommand(opts *options, registry site.Registry, stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "connector",
		Short: "Print an agent connector manifest",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			adapter, err := registry.Get(opts.siteID)
			if err != nil {
				return notFound(err.Error(), nil)
			}
			return writeJSON(stdout, connector.Build(adapter))
		},
	}
}

func newVersionCommand(stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print build metadata",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return writeJSON(stdout, map[string]any{"version": "0.1.0-dev", "schema_version": "1.0"})
		},
	}
}

func newDoctorCommand(opts *options, registry site.Registry, stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Print local diagnostics",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return writeJSON(stdout, map[string]any{
				"schema_version": "1.0",
				"cache_dir":      opts.cacheDir,
				"sites":          registry.Manifests(),
			})
		},
	}
}

func newSchemaCommand(stdout io.Writer) *cobra.Command {
	cmd := &cobra.Command{Use: "schema", Short: "Work with output schemas"}
	cmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List bundled schemas",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return writeJSON(stdout, map[string]any{"schema_version": "1.0", "schemas": coreschema.List()})
		},
	})
	return cmd
}

func newSyncCommand(opts *options, registry site.Registry, stdout io.Writer) *cobra.Command {
	var fetchPages bool
	var discoverSitemaps bool
	var maxPages int
	var rateLimit string
	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Build a local website index",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			adapter, err := registry.Get(opts.siteID)
			if err != nil {
				return notFound(err.Error(), nil)
			}
			docs := docsFromSeeds(adapter)
			if fetchPages || discoverSitemaps {
				enriched, err := liveDocs(cmd.Context(), adapter, docs, fetchPages, discoverSitemaps, maxPages, rateLimit)
				if err != nil {
					return err
				}
				docs = enriched
			}
			manifest, err := cache.Store{Root: opts.cacheDir}.WriteIndex(opts.siteID, docs, syncSource(fetchPages, discoverSitemaps))
			if err != nil {
				return err
			}
			return writeJSON(stdout, map[string]any{
				"schema_version": "1.0",
				"site":           opts.siteID,
				"stats": map[string]any{
					"indexed":           len(docs),
					"fetched":           countSource(docs, "page"),
					"metadata_only":     !fetchPages,
					"discover_sitemaps": discoverSitemaps,
				},
				"manifest": manifest,
				"next_actions": []string{
					"webcli search --site " + opts.siteID + " \"responses api\" --json",
					"webcli snapshot --site " + opts.siteID + " --jsonl",
				},
			})
		},
	}
	cmd.Flags().BoolVar(&fetchPages, "fetch-pages", false, "fetch and parse allowed public pages")
	cmd.Flags().BoolVar(&discoverSitemaps, "discover-sitemaps", false, "discover sitemap URLs through robots policy")
	cmd.Flags().IntVar(&maxPages, "max-pages", 0, "maximum pages to fetch")
	cmd.Flags().StringVar(&rateLimit, "rate-limit", "1rps", "polite fetch rate limit")
	return cmd
}

func newSearchCommand(opts *options, registry site.Registry, stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "search QUERY",
		Short: "Search the local website index",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			docs, _, err := readDocs(opts)
			if err != nil {
				return err
			}
			return writeJSON(stdout, index.Search(docs, args[0], opts.limit))
		},
	}
}

func newShowCommand(opts *options, registry site.Registry, stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "show REF",
		Short: "Show one indexed document",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			docs, _, err := readDocs(opts)
			if err != nil {
				return err
			}
			doc, ok := resolveDoc(docs, args[0])
			if !ok {
				return notFound("document not found", map[string]any{"ref": args[0], "next_action": "webcli search --site " + opts.siteID + " <query> --json"})
			}
			return writeJSON(stdout, map[string]any{"schema_version": "1.0", "item": doc, "next_actions": doc.NextActions})
		},
	}
}

func newSnapshotCommand(opts *options, registry site.Registry, stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "snapshot",
		Short: "Export all indexed documents as an agent-ready dataset",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			docs, _, err := readDocs(opts)
			if err != nil {
				return err
			}
			return writeItems(stdout, opts, docs)
		},
	}
}

func newExportCommand(opts *options, registry site.Registry, stdout io.Writer) *cobra.Command {
	var ref string
	cmd := &cobra.Command{
		Use:   "export",
		Short: "Export indexed documents",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			docs, _, err := readDocs(opts)
			if err != nil {
				return err
			}
			if ref != "" {
				if doc, ok := resolveDoc(docs, ref); ok {
					docs = []site.Document{doc}
				} else {
					docs = nil
				}
			}
			return writeItems(stdout, opts, docs)
		},
	}
	cmd.Flags().StringVar(&ref, "ref", "", "export one stable ref")
	return cmd
}

func newBrowseCommand(opts *options, registry site.Registry, stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "browse",
		Short: "Browse indexed namespaces",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			docs, _, err := readDocs(opts)
			if err != nil {
				return err
			}
			counts := map[string]int{}
			for _, doc := range docs {
				counts[doc.Namespace]++
			}
			return writeJSON(stdout, map[string]any{"schema_version": "1.0", "site": opts.siteID, "namespaces": counts, "doc_count": len(docs)})
		},
	}
}

func newTreeCommand(opts *options, registry site.Registry, stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "tree",
		Short: "Render indexed refs as a tree",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			docs, _, err := readDocs(opts)
			if err != nil {
				return err
			}
			refs := make([]string, 0, len(docs))
			for _, doc := range docs {
				refs = append(refs, doc.Ref)
			}
			sort.Strings(refs)
			return writeJSON(stdout, map[string]any{"schema_version": "1.0", "site": opts.siteID, "refs": refs})
		},
	}
}

func newEvalCommand(opts *options, registry site.Registry, stdout io.Writer) *cobra.Command {
	var queryFile string
	cmd := &cobra.Command{
		Use:   "eval",
		Short: "Evaluate local search quality",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			adapter, err := registry.Get(opts.siteID)
			if err != nil {
				return notFound(err.Error(), nil)
			}
			docs, _, err := readDocs(opts)
			if err != nil {
				return err
			}
			cases := adapter.EvalQueries()
			if queryFile != "" {
				cases, err = readQueryCases(queryFile)
				if err != nil {
					return err
				}
			}
			result := runEval(docs, cases)
			return writeJSON(stdout, result)
		},
	}
	cmd.Flags().StringVar(&queryFile, "queries", "", "JSONL query suite")
	return cmd
}

func docsFromSeeds(adapter site.Adapter) []site.Document {
	seeds := adapter.Seeds()
	docs := make([]site.Document, 0, len(seeds))
	for _, seed := range seeds {
		docs = append(docs, site.DocumentFromSeed(adapter, seed))
	}
	return docs
}

func liveDocs(ctx context.Context, adapter site.Adapter, docs []site.Document, fetchPages bool, discoverSitemaps bool, maxPages int, rateLimit string) ([]site.Document, error) {
	if maxPages <= 0 {
		maxPages = 5
	}
	pol := policy.New(adapter)
	client := fetch.New(15*time.Second, rateLimit)
	if discoverSitemaps {
		for _, base := range adapter.Manifest().BaseURLs {
			robotsURL := robotsURLFor(base)
			body, err := client.Get(ctx, robotsURL)
			if err != nil {
				return nil, appError{Code: "ROBOTS_UNAVAILABLE", Message: "robots policy unavailable", Details: map[string]any{"url": robotsURL}, Status: 3}
			}
			robots := policy.ParseRobots(string(body))
			discovered := 0
			for _, sitemapURL := range robots.Sitemaps {
				sitemapURL = resolveAgainst(robotsURL, sitemapURL)
				if err := pol.Check(sitemapURL); err != nil {
					continue
				}
				for _, rawURL := range sitemapPageURLs(ctx, client, pol, robots, sitemapURL, maxPages-discovered) {
					if discovered >= maxPages {
						break
					}
					if err := pol.Check(rawURL); err == nil && !hasDoc(docs, rawURL) {
						docs = append(docs, site.Document{Ref: site.RefFromURL(rawURL), URL: rawURL, Title: site.RefFromURL(rawURL), Kind: site.PageKindUnknown, Site: adapter.Manifest().ID, Namespace: "discovered", ContentType: "text/html", Metadata: map[string]string{}, Source: "sitemap", NextActions: []string{"webcli show --site " + adapter.Manifest().ID + " " + site.RefFromURL(rawURL) + " --json"}})
						discovered++
					}
				}
			}
		}
	}
	if !fetchPages {
		return docs, nil
	}
	limit := maxPages
	if limit > len(docs) {
		limit = len(docs)
	}
	for i := 0; i < limit; i++ {
		if err := pol.Check(docs[i].URL); err != nil {
			return nil, err
		}
		body, err := client.Get(ctx, docs[i].URL)
		if err != nil {
			return nil, err
		}
		docs[i] = adapter.Parse(docs[i].URL, string(body))
	}
	return docs, nil
}

func sitemapPageURLs(ctx context.Context, client fetch.Client, pol policy.Policy, robots policy.Robots, sitemapURL string, limit int) []string {
	if limit <= 0 {
		return nil
	}
	body, err := client.Get(ctx, sitemapURL)
	if err != nil {
		return nil
	}
	var out []string
	for _, rawURL := range discovery.ParseSitemap(body) {
		rawURL = resolveAgainst(sitemapURL, rawURL)
		if len(out) >= limit {
			break
		}
		if err := pol.Check(rawURL); err != nil || !robotsAllowsURL(robots, rawURL) {
			continue
		}
		if looksLikeSitemap(rawURL) {
			nested := sitemapPageURLs(ctx, client, pol, robots, rawURL, limit-len(out))
			out = append(out, nested...)
			continue
		}
		out = append(out, rawURL)
	}
	return out
}

func syncSource(fetchPages bool, discoverSitemaps bool) string {
	parts := []string{"seeds"}
	if discoverSitemaps {
		parts = append(parts, "sitemap")
	}
	if fetchPages {
		parts = append(parts, "pages")
	}
	return strings.Join(parts, "+")
}

func readDocs(opts *options) ([]site.Document, cache.Manifest, error) {
	docs, manifest, err := cache.Store{Root: opts.cacheDir}.ReadIndex(opts.siteID)
	if err != nil {
		return nil, cache.Manifest{}, notFound("local index not found", map[string]any{"next_action": "webcli sync --site " + opts.siteID + " --json"})
	}
	return docs, manifest, nil
}

func resolveDoc(docs []site.Document, ref string) (site.Document, bool) {
	normalized := site.NormalizeRef(ref)
	for _, doc := range docs {
		if doc.Ref == normalized || site.NormalizeRef(doc.URL) == normalized || strings.EqualFold(doc.URL, ref) {
			return doc, true
		}
	}
	return site.Document{}, false
}

func writeItems(stdout io.Writer, opts *options, docs []site.Document) error {
	if opts.format == "jsonl" {
		for _, doc := range docs {
			if err := writeJSONLine(stdout, doc); err != nil {
				return err
			}
		}
		return nil
	}
	return writeJSON(stdout, export.Build(opts.siteID, docs))
}

func countSource(docs []site.Document, source string) int {
	count := 0
	for _, doc := range docs {
		if doc.Source == source {
			count++
		}
	}
	return count
}

func robotsURLFor(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}
	return parsed.Scheme + "://" + parsed.Host + "/robots.txt"
}

func robotsAllowsURL(robots policy.Robots, rawURL string) bool {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	path := parsed.EscapedPath()
	if path == "" {
		path = "/"
	}
	return robots.Allowed(path)
}

func hasDoc(docs []site.Document, rawURL string) bool {
	ref := site.RefFromURL(rawURL)
	for _, doc := range docs {
		if doc.Ref == ref || doc.URL == rawURL {
			return true
		}
	}
	return false
}

func looksLikeSitemap(rawURL string) bool {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	return strings.HasSuffix(strings.ToLower(parsed.Path), ".xml")
}

func resolveAgainst(baseURL string, rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}
	if parsed.IsAbs() {
		return parsed.String()
	}
	base, err := url.Parse(baseURL)
	if err != nil {
		return rawURL
	}
	return base.ResolveReference(parsed).String()
}

func writeJSON(w io.Writer, value any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(value)
}

func writeJSONLine(w io.Writer, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(w, string(data))
	return err
}

func notFound(message string, details map[string]any) appError {
	return appError{Code: "NOT_FOUND", Message: message, Details: details, Status: 2}
}

func mapKnownError(err error) (appError, bool) {
	var policyErr policy.Error
	if errors.As(err, &policyErr) {
		return appError{Code: policyErr.Code, Message: policyErr.Message, Status: 3}, true
	}
	message := err.Error()
	if strings.HasPrefix(message, "HTTP_") {
		return appError{Code: "HTTP_ERROR", Message: message, Status: 1}, true
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return appError{Code: "FETCH_INTERRUPTED", Message: message, Status: 1}, true
	}
	return appError{}, false
}

type evalResponse struct {
	SchemaVersion string       `json:"schema_version"`
	Summary       evalSummary  `json:"summary"`
	Results       []evalResult `json:"results"`
}

type evalSummary struct {
	Total          int     `json:"total"`
	Passed         int     `json:"passed"`
	Failed         int     `json:"failed"`
	CriticalFailed int     `json:"critical_failed"`
	MRR            float64 `json:"mrr"`
	RecallAtK      float64 `json:"recall_at_k"`
}

type evalResult struct {
	Query        string   `json:"query"`
	Passed       bool     `json:"passed"`
	Critical     bool     `json:"critical"`
	ExpectedRefs []string `json:"expected_refs"`
	TopRefs      []string `json:"top_refs"`
	Reciprocal   float64  `json:"reciprocal_rank"`
}

func runEval(docs []site.Document, cases []site.QueryCase) evalResponse {
	var out evalResponse
	out.SchemaVersion = "1.0"
	for _, item := range cases {
		response := index.Search(docs, item.Query, 10)
		topRefs := make([]string, 0, len(response.Items))
		for _, result := range response.Items {
			topRefs = append(topRefs, result.Ref)
		}
		reciprocal := reciprocalRank(topRefs, item.ExpectedRefs)
		passed := reciprocal > 0
		if passed {
			out.Summary.Passed++
		} else {
			out.Summary.Failed++
			if item.Critical {
				out.Summary.CriticalFailed++
			}
		}
		out.Summary.MRR += reciprocal
		out.Results = append(out.Results, evalResult{Query: item.Query, Passed: passed, Critical: item.Critical, ExpectedRefs: item.ExpectedRefs, TopRefs: topRefs, Reciprocal: reciprocal})
	}
	out.Summary.Total = len(cases)
	if out.Summary.Total > 0 {
		out.Summary.MRR = out.Summary.MRR / float64(out.Summary.Total)
		out.Summary.RecallAtK = float64(out.Summary.Passed) / float64(out.Summary.Total)
	}
	return out
}

func reciprocalRank(topRefs []string, expected []string) float64 {
	for rank, ref := range topRefs {
		for _, want := range expected {
			if ref == want {
				return 1 / float64(rank+1)
			}
		}
	}
	return 0
}

func readQueryCases(path string) ([]site.QueryCase, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var cases []site.QueryCase
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var item site.QueryCase
		if err := json.Unmarshal(scanner.Bytes(), &item); err != nil {
			return nil, err
		}
		cases = append(cases, item)
	}
	return cases, scanner.Err()
}
