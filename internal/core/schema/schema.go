package schema

type Item struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

func List() []Item {
	names := []string{"version", "error", "sync", "search", "show", "snapshot-item", "export", "browse", "tree", "eval", "agent-connector", "doctor", "schema-list"}
	out := make([]Item, 0, len(names))
	for _, name := range names {
		out = append(out, Item{Name: name, Path: "schemas/" + name + ".schema.json"})
	}
	return out
}
