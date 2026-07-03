package openai_docs

import "testing"

func TestAdapterSeedsAndParse(t *testing.T) {
	adapter := New()
	if adapter.Manifest().ID != "openai-docs" || len(adapter.Seeds()) == 0 {
		t.Fatalf("bad adapter manifest or seeds")
	}
	doc := adapter.Parse("https://developers.openai.com/api/docs/guides/migrate-to-responses", `<html><head><title>Migrate to Responses API</title><meta name="description" content="Create responses"></head><body><main><h1>Responses API</h1><p>Use model responses.</p></main></body></html>`)
	if doc.Ref != "api/docs/guides/migrate-to-responses" || doc.Title != "Migrate to Responses API" || doc.Snippet != "Create responses" || len(doc.NextActions) == 0 {
		t.Fatalf("doc = %#v", doc)
	}
}
