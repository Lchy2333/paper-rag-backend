package chunker

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// SupplementPages keeps the existing structured chunks and adds independently
// extracted chunks on pages where they contain a missing or reordered passage.
func SupplementPages(primary []Chunk, pages []string, cfg ChunkConfig) []Chunk {
	known := make(map[int][]string)
	for _, c := range primary {
		known[c.Page] = append(known[c.Page], comparableText(strings.ReplaceAll(c.Content, " | ", " ")))
	}
	knownPage := make(map[int]string, len(known))
	for page, parts := range known {
		knownPage[page] = strings.Join(parts, "")
	}
	cleanPages := make([]string, len(pages))
	for i, page := range pages {
		cleanPages[i] = strings.ReplaceAll(page, "\x00", "")
	}
	for _, extra := range SplitPages(cleanPages, cfg) {
		text := comparableText(extra.Content)
		if text == "" || strings.ContainsRune(text, '\uFFFD') {
			continue
		}
		if hasMissingPassage(knownPage[extra.Page], text) {
			primary = append(primary, extra)
		}
	}
	return primary
}

func comparableText(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || r == '\u00ad' {
			return -1
		}
		return r
	}, norm.NFKC.String(text))
}

func hasMissingPassage(primary, alternate string) bool {
	const passageLength = 48
	if primary == "" {
		return true
	}
	runes := []rune(alternate)
	if len(runes) < passageLength || strings.Contains(primary, alternate) {
		return false
	}
	for start := 0; start+passageLength <= len(runes); start += passageLength / 2 {
		if !strings.Contains(primary, string(runes[start:start+passageLength])) {
			return true
		}
	}
	return !strings.Contains(primary, string(runes[len(runes)-passageLength:]))
}
