package specweb

import (
	"fmt"
	"html/template"
	"os"
	"strings"
)

// GlossaryEntry represents a single term and its definition from GLOSSARY.md.
type GlossaryEntry struct {
	Term string
	ID   string
	Body template.HTML
}

// ParseGlossary parses <langDir>/GLOSSARY.md (## term headings) into GlossaryEntry items.
func ParseGlossary(glossaryPath string) ([]GlossaryEntry, error) {
	data, err := os.ReadFile(glossaryPath)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", glossaryPath, err)
	}

	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	var entries []GlossaryEntry
	var curTerm string
	var curLines []string

	flush := func() {
		if curTerm == "" {
			return
		}
		rendered := RenderMarkdown(strings.Join(curLines, "\n"), "./")
		entries = append(entries, GlossaryEntry{
			Term: curTerm,
			ID:   slugifyTerm(curTerm),
			Body: template.HTML(rendered.HTML),
		})
	}

	for _, line := range lines {
		if term, ok := strings.CutPrefix(strings.TrimSpace(line), "## "); ok {
			flush()
			curTerm = strings.TrimSpace(term)
			curLines = nil
			continue
		}
		if curTerm != "" {
			curLines = append(curLines, line)
		}
	}
	flush()

	return entries, nil
}

func slugifyTerm(s string) string {
	var b strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash && b.Len() > 0 {
			b.WriteByte('-')
			prevDash = true
		}
	}
	return strings.TrimRight(b.String(), "-")
}
