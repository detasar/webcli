package index

import (
	"testing"

	"github.com/detasar/webcli/internal/core/site"
)

func TestSearchReturnsAgentActions(t *testing.T) {
	docs := []site.Document{{
		Ref: "api/docs/guides/migrate-to-responses", URL: "https://developers.openai.com/api/docs/guides/migrate-to-responses", Title: "Migrate to Responses API", Site: "openai-docs", Kind: site.PageKindGuide, ContentType: "text/html", Snippet: "Create model responses.", Metadata: map[string]string{}, NextActions: []string{"webcli show --site openai-docs api/docs/guides/migrate-to-responses --json"}, Weight: 10,
	}}
	response := Search(docs, "responses api", 10)
	if response.Count != 1 || response.Items[0].Ref != "api/docs/guides/migrate-to-responses" || len(response.Items[0].NextActions) == 0 {
		t.Fatalf("response = %#v", response)
	}
}
