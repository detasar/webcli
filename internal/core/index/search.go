package index

import (
	"sort"
	"strings"

	"github.com/detasar/webcli/internal/core/site"
)

type Response struct {
	Query           string        `json:"query"`
	NormalizedQuery string        `json:"normalized_query"`
	Count           int           `json:"count"`
	Items           []SearchItem  `json:"items"`
	Index           IndexMetadata `json:"index"`
}

type IndexMetadata struct {
	Site     string `json:"site"`
	DocCount int    `json:"doc_count"`
}

type SearchItem struct {
	Rank        int               `json:"rank"`
	Score       float64           `json:"score"`
	Ref         string            `json:"ref"`
	URL         string            `json:"url"`
	Title       string            `json:"title"`
	Kind        site.PageKind     `json:"kind"`
	Site        string            `json:"site"`
	ContentType string            `json:"content_type"`
	Snippet     string            `json:"snippet"`
	Metadata    map[string]string `json:"metadata"`
	NextActions []string          `json:"next_actions"`
}

func Search(docs []site.Document, query string, limit int) Response {
	normalized := normalize(query)
	if limit <= 0 {
		limit = 20
	}
	var items []SearchItem
	for _, doc := range docs {
		score := score(doc, normalized)
		if score <= 0 {
			continue
		}
		items = append(items, SearchItem{
			Score:       score,
			Ref:         doc.Ref,
			URL:         doc.URL,
			Title:       doc.Title,
			Kind:        doc.Kind,
			Site:        doc.Site,
			ContentType: doc.ContentType,
			Snippet:     doc.Snippet,
			Metadata:    doc.Metadata,
			NextActions: doc.NextActions,
		})
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Score == items[j].Score {
			return items[i].Ref < items[j].Ref
		}
		return items[i].Score > items[j].Score
	})
	if len(items) > limit {
		items = items[:limit]
	}
	for i := range items {
		items[i].Rank = i + 1
	}
	meta := IndexMetadata{}
	if len(docs) > 0 {
		meta.Site = docs[0].Site
	}
	meta.DocCount = len(docs)
	return Response{Query: strings.TrimSpace(query), NormalizedQuery: normalized, Count: len(items), Items: items, Index: meta}
}

func score(doc site.Document, query string) float64 {
	if query == "" {
		return 0
	}
	fields := []struct {
		text   string
		weight float64
	}{
		{doc.Title, 10},
		{doc.Ref, 7},
		{doc.Snippet, 5},
		{doc.Text, 2},
		{doc.Namespace, 1},
	}
	total := 0.0
	for _, term := range strings.Fields(query) {
		matched := false
		for _, field := range fields {
			if strings.Contains(normalize(field.text), term) {
				total += field.weight
				matched = true
			}
		}
		if !matched {
			return 0
		}
	}
	return total + float64(doc.Weight)/10
}

func normalize(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	replacer := strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n")
	return replacer.Replace(value)
}
