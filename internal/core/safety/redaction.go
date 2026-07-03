package safety

import "regexp"

var patterns = []struct {
	re   *regexp.Regexp
	repl string
}{
	{regexp.MustCompile(`(?i)(api[_-]?key|token|secret|password)=([^&\s]+)`), `$1=[REDACTED]`},
	{regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`), `[REDACTED_EMAIL]`},
	{regexp.MustCompile(`sk-[A-Za-z0-9_-]{12,}`), `[REDACTED_TOKEN]`},
}

func Redact(value string) string {
	for _, item := range patterns {
		value = item.re.ReplaceAllString(value, item.repl)
	}
	return value
}
