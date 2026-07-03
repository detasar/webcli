package discovery

import (
	"encoding/xml"
	"strings"
)

type urlSet struct {
	URLs []struct {
		Loc string `xml:"loc"`
	} `xml:"url"`
}

type sitemapIndex struct {
	Sitemaps []struct {
		Loc string `xml:"loc"`
	} `xml:"sitemap"`
}

func ParseSitemap(data []byte) []string {
	var urls urlSet
	if err := xml.Unmarshal(data, &urls); err == nil && len(urls.URLs) > 0 {
		out := make([]string, 0, len(urls.URLs))
		for _, item := range urls.URLs {
			if strings.TrimSpace(item.Loc) != "" {
				out = append(out, strings.TrimSpace(item.Loc))
			}
		}
		return out
	}
	var index sitemapIndex
	if err := xml.Unmarshal(data, &index); err == nil && len(index.Sitemaps) > 0 {
		out := make([]string, 0, len(index.Sitemaps))
		for _, item := range index.Sitemaps {
			if strings.TrimSpace(item.Loc) != "" {
				out = append(out, strings.TrimSpace(item.Loc))
			}
		}
		return out
	}
	return nil
}
