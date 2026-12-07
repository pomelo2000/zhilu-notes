package plain

import (
	"html"
	"regexp"
	"strings"
)

var (
	blockTagPattern = regexp.MustCompile(`(?i)</?(p|div|h[1-6]|li|ul|ol|blockquote|section|article|br)[^>]*>`)
	anyTagPattern   = regexp.MustCompile(`(?i)<[^>]+>`)
)

func FromHTML(value string) string {
	if strings.TrimSpace(value) == "" {
		return ""
	}

	normalized := strings.ReplaceAll(value, "\r\n", "\n")
	normalized = blockTagPattern.ReplaceAllString(normalized, "\n")
	normalized = anyTagPattern.ReplaceAllString(normalized, "")
	normalized = html.UnescapeString(normalized)

	lines := strings.Split(normalized, "\n")
	for index, line := range lines {
		lines[index] = strings.Join(strings.Fields(strings.TrimSpace(line)), " ")
	}
	return strings.TrimSpace(strings.Join(compact(lines), "\n"))
}

func Inline(value string) string {
	return strings.Join(strings.Fields(FromHTML(value)), " ")
}

func compact(lines []string) []string {
	result := make([]string, 0, len(lines))
	previousBlank := false
	for _, line := range lines {
		if line == "" {
			if previousBlank {
				continue
			}
			previousBlank = true
			result = append(result, "")
			continue
		}
		previousBlank = false
		result = append(result, line)
	}
	return result
}
