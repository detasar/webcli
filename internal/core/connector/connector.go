package connector

import "github.com/detasar/webcli/internal/core/site"

type Manifest struct {
	SchemaVersion string        `json:"schema_version"`
	Name          string        `json:"name"`
	Version       string        `json:"version"`
	Motto         string        `json:"motto"`
	Site          site.Manifest `json:"site"`
	Protocol      Protocol      `json:"protocol"`
	Commands      []Command     `json:"commands"`
	ExitCodes     []ExitCode    `json:"exit_codes"`
	Environment   Environment   `json:"environment"`
	Safety        []string      `json:"safety"`
	NextActions   []string      `json:"next_actions"`
}

type Protocol struct {
	Stdout       string   `json:"stdout"`
	Stderr       string   `json:"stderr"`
	Formats      []string `json:"formats"`
	RefSemantics string   `json:"ref_semantics"`
}

type Command struct {
	Name         string   `json:"name"`
	Description  string   `json:"description"`
	Argv         []string `json:"argv"`
	OutputSchema string   `json:"output_schema"`
	RequiresSync bool     `json:"requires_sync"`
}

type ExitCode struct {
	Code    int    `json:"code"`
	Name    string `json:"name"`
	Meaning string `json:"meaning"`
}

type Environment struct {
	CacheDirFlag string `json:"cache_dir_flag"`
	CacheDirEnv  string `json:"cache_dir_env"`
}

func Build(adapter site.Adapter) Manifest {
	siteManifest := adapter.Manifest()
	siteID := siteManifest.ID
	return Manifest{
		SchemaVersion: "1.0",
		Name:          "webcli agent connector",
		Version:       "0.1.0-dev",
		Motto:         "CLI is the new MCP",
		Site:          siteManifest,
		Protocol: Protocol{
			Stdout:       "data-only JSON or JSONL",
			Stderr:       "diagnostics and JSON error envelopes only",
			Formats:      []string{"json", "jsonl"},
			RefSemantics: "Use ref values from search/tree/snapshot/show as stable inputs to show and export.",
		},
		Commands: []Command{
			{Name: "sync", Description: "Build or refresh the local site index.", Argv: []string{"webcli", "sync", "--site", siteID, "--json"}, OutputSchema: "schemas/sync.schema.json"},
			{Name: "search", Description: "Search the local index and receive ranked refs with next actions.", Argv: []string{"webcli", "search", "--site", siteID, "<query>", "--json"}, OutputSchema: "schemas/search.schema.json", RequiresSync: true},
			{Name: "show", Description: "Resolve a ref, URL, or slug into one indexed document.", Argv: []string{"webcli", "show", "--site", siteID, "<ref>", "--json"}, OutputSchema: "schemas/show.schema.json", RequiresSync: true},
			{Name: "snapshot", Description: "Emit all indexed documents as retrieval-ready JSONL.", Argv: []string{"webcli", "snapshot", "--site", siteID, "--jsonl"}, OutputSchema: "schemas/snapshot-item.schema.json", RequiresSync: true},
			{Name: "export", Description: "Export all documents or one ref as JSON/JSONL.", Argv: []string{"webcli", "export", "--site", siteID, "--ref", "<ref>", "--jsonl"}, OutputSchema: "schemas/export.schema.json", RequiresSync: true},
			{Name: "browse", Description: "Summarize indexed namespaces.", Argv: []string{"webcli", "browse", "--site", siteID, "--json"}, OutputSchema: "schemas/browse.schema.json", RequiresSync: true},
			{Name: "tree", Description: "List refs for traversal and planning.", Argv: []string{"webcli", "tree", "--site", siteID, "--json"}, OutputSchema: "schemas/tree.schema.json", RequiresSync: true},
			{Name: "eval", Description: "Run search quality evals against expected refs.", Argv: []string{"webcli", "eval", "--site", siteID, "--queries", "testdata/eval/" + siteID + ".jsonl", "--json"}, OutputSchema: "schemas/eval.schema.json", RequiresSync: true},
			{Name: "doctor", Description: "Inspect local environment and registered sites.", Argv: []string{"webcli", "doctor", "--json"}, OutputSchema: "schemas/doctor.schema.json"},
			{Name: "schema list", Description: "Discover bundled output schemas.", Argv: []string{"webcli", "schema", "list", "--json"}, OutputSchema: "schemas/schema-list.schema.json"},
			{Name: "connector", Description: "Emit this agent connector manifest.", Argv: []string{"webcli", "connector", "--site", siteID, "--json"}, OutputSchema: "schemas/agent-connector.schema.json"},
		},
		ExitCodes: []ExitCode{
			{Code: 0, Name: "OK", Meaning: "Command succeeded."},
			{Code: 1, Name: "RUNTIME_ERROR", Meaning: "Unexpected runtime, IO, HTTP, or validation error."},
			{Code: 2, Name: "NOT_FOUND", Meaning: "Site, local index, or ref was not found."},
			{Code: 3, Name: "POLICY_ERROR", Meaning: "Robots, host policy, denylist, or URL safety check blocked the action."},
		},
		Environment: Environment{CacheDirFlag: "--cache-dir", CacheDirEnv: "WEBCLI_CACHE_DIR"},
		Safety: []string{
			"Do not attempt login, credential capture, cookie/session import, private endpoint discovery, or anti-bot bypass.",
			"Run sync before search/show/snapshot/export unless a cache is already present.",
			"Use --fetch-pages only when live public fetching is intended and bounded with --max-pages.",
		},
		NextActions: []string{
			"webcli sync --site " + siteID + " --json",
			"webcli search --site " + siteID + " \"responses api\" --json",
			"webcli schema list --json",
		},
	}
}
