package export

import "github.com/detasar/webcli/internal/core/site"

type Response struct {
	Site   string          `json:"site"`
	Count  int             `json:"count"`
	Items  []site.Document `json:"items"`
	Schema string          `json:"schema_version"`
}

func Build(siteID string, docs []site.Document) Response {
	return Response{Site: siteID, Count: len(docs), Items: docs, Schema: "1.0"}
}
