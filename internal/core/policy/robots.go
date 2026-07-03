package policy

import "strings"

type Robots struct {
	Sitemaps []string
	disallow []string
	allow    []string
}

func ParseRobots(body string) Robots {
	var out Robots
	active := false
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if idx := strings.Index(line, "#"); idx >= 0 {
			line = strings.TrimSpace(line[:idx])
		}
		if line == "" || !strings.Contains(line, ":") {
			continue
		}
		key, value, _ := strings.Cut(line, ":")
		key = strings.ToLower(strings.TrimSpace(key))
		value = strings.TrimSpace(value)
		switch key {
		case "user-agent":
			active = value == "*"
		case "sitemap":
			if value != "" {
				out.Sitemaps = append(out.Sitemaps, value)
			}
		case "disallow":
			if active && value != "" {
				out.disallow = append(out.disallow, value)
			}
		case "allow":
			if active && value != "" {
				out.allow = append(out.allow, value)
			}
		}
	}
	return out
}

func (r Robots) Allowed(path string) bool {
	if path == "" {
		path = "/"
	}
	bestAllow := 0
	for _, rule := range r.allow {
		if strings.HasPrefix(path, rule) && len(rule) > bestAllow {
			bestAllow = len(rule)
		}
	}
	bestDeny := 0
	for _, rule := range r.disallow {
		if strings.HasPrefix(path, rule) && len(rule) > bestDeny {
			bestDeny = len(rule)
		}
	}
	return bestDeny == 0 || bestAllow >= bestDeny
}
