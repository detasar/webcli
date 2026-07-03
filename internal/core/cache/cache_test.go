package cache

import (
	"testing"

	"github.com/detasar/webcli/internal/core/site"
)

func TestStoreWriteReadIndex(t *testing.T) {
	store := Store{Root: t.TempDir()}
	docs := []site.Document{{Ref: "docs/a", URL: "https://example.test/docs/a", Title: "A", Site: "test", Metadata: map[string]string{}, NextActions: []string{"show"}}}
	manifest, err := store.WriteIndex("test", docs, "test")
	if err != nil {
		t.Fatalf("write index: %v", err)
	}
	readDocs, readManifest, err := store.ReadIndex("test")
	if err != nil {
		t.Fatalf("read index: %v", err)
	}
	if manifest.DocCount != 1 || readManifest.DocCount != 1 || len(readDocs) != 1 || readDocs[0].Ref != "docs/a" {
		t.Fatalf("manifest=%#v readManifest=%#v docs=%#v", manifest, readManifest, readDocs)
	}
}
