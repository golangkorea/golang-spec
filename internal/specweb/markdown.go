package specweb

import (
	"html"
	"regexp"
	"strconv"
	"strings"
)

// Heading represents an h2 subsection heading shown in the On-This-Page TOC.
type Heading struct {
	Level int
	Title string
	ID    string
}

// RenderedDoc holds the rendered HTML and metadata extracted from a Markdown file.
type RenderedDoc struct {
	Title    string
	HTML     string
	Headings []Heading
}

var (
	headingLinkRe   = regexp.MustCompile(`^(#{1,3})\s+\[([^\]]+)\]\(#([^)]+)\)\s*$`)
	headingPlainRe  = regexp.MustCompile(`^(#{1,3})\s+(.+?)\s*(?:\{#([^}]+)\})?\s*$`)
	ulItemRe        = regexp.MustCompile(`^(\s*)[*-]\s+(.*)$`)
	olItemRe        = regexp.MustCompile(`^(\s*)(\d+)\.\s+(.*)$`)
	fenceStartRe    = regexp.MustCompile("^(\\s*)```([a-zA-Z0-9_-]*)\\s*$")
	doubleCodeRe    = regexp.MustCompile("``((?:[^`]|`[^`])+?)``")
	singleCodeRe    = regexp.MustCompile("`([^`\n]+)`")
	versionBadgeRe  = regexp.MustCompile(`\[\[(Go\s+[0-9.]+)\]\(([^)\s]+)\)\]`)
	mdLinkRe        = regexp.MustCompile(`\[([^\]]+)\]\(([^)\s]+)\)`)
	subTagRe        = regexp.MustCompile(`<sub>([^<]*)</sub>`)
	supTagRe        = regexp.MustCompile(`<sup>([^<]*)</sup>`)
	brTagRe         = regexp.MustCompile(`<br\s*/?>`)
	boldRe          = regexp.MustCompile(`\*\*([^\s*](?:[^*\n]*?[^\s*])?)\*\*`)
	italicRe        = regexp.MustCompile(`\*([^\s*](?:[^*\n]*?[^\s*])?)\*`)
	preHrefRe       = regexp.MustCompile(`href="([^"]+)"`)
)

// RenderMarkdown converts a Go Spec Markdown document to clean HTML, rewriting internal
// links relative to langRel ("./" for root pages, "../" for chapter subpages).
func RenderMarkdown(md, langRel string) RenderedDoc {
	normalized := strings.ReplaceAll(md, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	var doc RenderedDoc
	var b strings.Builder
	renderBlockLines(lines, langRel, true, &doc, &b)
	doc.HTML = b.String()
	return doc
}

// ExtractPlainText returns a compact plain-text summary suitable for client-side search indexing.
func ExtractPlainText(md string) string {
	normalized := strings.ReplaceAll(md, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	var parts []string
	inFence := false
	inPre := false
	for _, line := range lines {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "```") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		if strings.HasPrefix(trim, "<pre") {
			inPre = true
		}
		if inPre {
			if strings.Contains(trim, "</pre>") {
				inPre = false
			}
			continue
		}
		if trim == "" {
			continue
		}
		if hm := headingLinkRe.FindStringSubmatch(trim); len(hm) == 4 {
			parts = append(parts, hm[2])
			continue
		}
		// Strip markdown links and tags
		cleaned := versionBadgeRe.ReplaceAllString(trim, "$1")
		cleaned = mdLinkRe.ReplaceAllString(cleaned, "$1")
		cleaned = strings.NewReplacer("`", "", "*", "", "<sub>", "", "</sub>", "", "<sup>", "", "</sup>", "", "<br>", " ").Replace(cleaned)
		parts = append(parts, cleaned)
	}
	joined := strings.Join(parts, " ")
	fields := strings.Fields(joined)
	joined = strings.Join(fields, " ")
	runes := []rune(joined)
	if len(runes) > 360 {
		return string(runes[:360]) + "…"
	}
	return joined
}

func renderBlockLines(lines []string, langRel string, topLevel bool, doc *RenderedDoc, b *strings.Builder) {
	i := 0
	for i < len(lines) {
		raw := lines[i]
		trim := strings.TrimSpace(raw)
		if trim == "" {
			i++
			continue
		}

		// Horizontal rule
		if trim == "---" || trim == "***" {
			b.WriteString("<hr />\n")
			i++
			continue
		}

		// Heading
		if topLevel {
			if hm := headingLinkRe.FindStringSubmatch(trim); len(hm) == 4 {
				level := len(hm[1])
				title := strings.TrimSpace(hm[2])
				id := strings.TrimSpace(hm[3])
				writeHeading(level, title, id, langRel, doc, b)
				i++
				continue
			}
			if hm := headingPlainRe.FindStringSubmatch(trim); len(hm) == 4 {
				level := len(hm[1])
				title := strings.TrimSpace(hm[2])
				id := strings.TrimSpace(hm[3])
				if id == "" {
					id = slugifyTerm(title)
				}
				writeHeading(level, title, id, langRel, doc, b)
				i++
				continue
			}
		}

		// Fenced code block
		if fm := fenceStartRe.FindStringSubmatch(raw); len(fm) == 3 {
			indentLen := len(fm[1])
			lang := fm[2]
			i++
			var codeLines []string
			for i < len(lines) {
				if strings.TrimSpace(lines[i]) == "```" {
					i++
					break
				}
				codeLines = append(codeLines, trimLeadingSpaces(lines[i], indentLen))
				i++
			}
			writeCodeBlock(lang, strings.Join(codeLines, "\n"), langRel, b)
			continue
		}

		// Raw <pre> block (EBNF, grammar, or subscript equations)
		if strings.HasPrefix(trim, "<pre") {
			indentLen := len(raw) - len(strings.TrimLeft(raw, " \t"))
			var preLines []string
			for i < len(lines) {
				line := trimLeadingSpaces(lines[i], indentLen)
				preLines = append(preLines, line)
				i++
				if strings.Contains(line, "</pre>") {
					break
				}
			}
			writeRawPre(strings.Join(preLines, "\n"), langRel, b)
			continue
		}

		// Blockquote
		if strings.HasPrefix(trim, ">") {
			var quoteLines []string
			for i < len(lines) {
				qt := strings.TrimSpace(lines[i])
				if !strings.HasPrefix(qt, ">") {
					break
				}
				quoteLines = append(quoteLines, strings.TrimSpace(strings.TrimPrefix(qt, ">")))
				i++
			}
			b.WriteString("<blockquote>\n")
			renderBlockLines(quoteLines, langRel, false, doc, b)
			b.WriteString("</blockquote>\n")
			continue
		}

		// Unordered or ordered list
		if isListStart(raw) {
			nextIdx := renderListBlock(lines, i, langRel, doc, b)
			i = nextIdx
			continue
		}

		// Paragraph
		var paraLines []string
		for i < len(lines) {
			pt := strings.TrimSpace(lines[i])
			if pt == "" || strings.HasPrefix(pt, "<pre") || strings.HasPrefix(pt, ">") || fenceStartRe.MatchString(lines[i]) || isListStart(lines[i]) {
				break
			}
			if topLevel && (headingLinkRe.MatchString(pt) || headingPlainRe.MatchString(pt)) {
				break
			}
			paraLines = append(paraLines, pt)
			i++
		}
		if len(paraLines) > 0 {
			b.WriteString("<p>")
			b.WriteString(formatInline(strings.Join(paraLines, " "), langRel))
			b.WriteString("</p>\n")
		}
	}
}

func writeHeading(level int, title, id, langRel string, doc *RenderedDoc, b *strings.Builder) {
	if level == 1 && doc.Title == "" {
		doc.Title = title
	}
	if level == 2 {
		doc.Headings = append(doc.Headings, Heading{Level: level, Title: title, ID: id})
	}
	tag := "h" + strconv.Itoa(level)
	b.WriteString("<" + tag + ` id="` + html.EscapeString(id) + `">`)
	b.WriteString(formatInline(title, langRel))
	if level >= 2 {
		b.WriteString(` <a class="anchor-link" href="#` + html.EscapeString(id) + `" aria-label="Anchor link">#</a>`)
	}
	b.WriteString("</" + tag + ">\n")
}

func writeCodeBlock(lang, code, langRel string, b *strings.Builder) {
	label := lang
	if label == "" {
		label = "text"
	}
	copyLabel := "복사"
	if strings.HasPrefix(langRel, "./") || strings.HasPrefix(langRel, "../") {
		// Copy label handled by UI script or generic attribute; keep neutral aria + label
	}
	b.WriteString(`<div class="code-block">`)
	b.WriteString(`<div class="code-header"><span class="code-lang">` + html.EscapeString(label) + `</span>`)
	b.WriteString(`<button type="button" class="copy-btn" data-copy>` + copyLabel + `</button></div>`)
	b.WriteString(`<pre><code class="language-` + html.EscapeString(label) + `">`)
	b.WriteString(html.EscapeString(code))
	b.WriteString("</code></pre></div>\n")
}

func writeRawPre(raw, langRel string, b *strings.Builder) {
	rewritten := preHrefRe.ReplaceAllStringFunc(raw, func(match string) string {
		href := strings.TrimSuffix(strings.TrimPrefix(match, `href="`), `"`)
		return `href="` + html.EscapeString(rewriteURL(href, langRel)) + `"`
	})
	b.WriteString(rewritten)
	b.WriteByte('\n')
}

func isListStart(raw string) bool {
	return ulItemRe.MatchString(raw) || olItemRe.MatchString(raw)
}

func renderListBlock(lines []string, start int, langRel string, doc *RenderedDoc, b *strings.Builder) int {
	firstRaw := lines[start]
	ordered := false
	baseIndent := 0
	if m := olItemRe.FindStringSubmatch(firstRaw); len(m) == 4 {
		ordered = true
		baseIndent = len(m[1])
	} else if m := ulItemRe.FindStringSubmatch(firstRaw); len(m) == 3 {
		baseIndent = len(m[1])
	}

	tag := "ul"
	if ordered {
		tag = "ol"
	}
	b.WriteString("<" + tag + ">\n")

	i := start
	for i < len(lines) {
		raw := lines[i]
		if strings.TrimSpace(raw) == "" {
			// Check if list continues after blank line(s)
			j := i + 1
			for j < len(lines) && strings.TrimSpace(lines[j]) == "" {
				j++
			}
			if j < len(lines) && isSameListItem(lines[j], ordered, baseIndent) {
				i = j
				continue
			}
			break
		}
		if !isSameListItem(raw, ordered, baseIndent) {
			break
		}

		var itemFirst string
		var contIndent int
		if ordered {
			m := olItemRe.FindStringSubmatch(raw)
			itemFirst = m[3]
			contIndent = len(m[1]) + len(m[2]) + 2
		} else {
			m := ulItemRe.FindStringSubmatch(raw)
			itemFirst = m[2]
			contIndent = len(m[1]) + 2
		}
		i++

		var bodyLines []string
		if strings.TrimSpace(itemFirst) != "" {
			bodyLines = append(bodyLines, itemFirst)
		}

		for i < len(lines) {
			cur := lines[i]
			if strings.TrimSpace(cur) == "" {
				// Look ahead to see if next non-empty line is indented >= contIndent (part of this <li>)
				j := i + 1
				for j < len(lines) && strings.TrimSpace(lines[j]) == "" {
					j++
				}
				if j < len(lines) && leadingSpaces(lines[j]) >= contIndent {
					bodyLines = append(bodyLines, "")
					i++
					continue
				}
				break
			}
			if isSameListItem(cur, ordered, baseIndent) || (leadingSpaces(cur) <= baseIndent && isListStart(cur)) {
				break
			}
			if leadingSpaces(cur) < contIndent && leadingSpaces(cur) <= baseIndent {
				break
			}
			bodyLines = append(bodyLines, trimLeadingSpaces(cur, contIndent))
			i++
		}

		var itemBuf strings.Builder
		renderBlockLines(bodyLines, langRel, false, doc, &itemBuf)
		inner := strings.TrimSpace(itemBuf.String())
		// Unwrap single <p>...</p> inside simple <li> items for clean typography
		if strings.HasPrefix(inner, "<p>") && strings.HasSuffix(inner, "</p>") && strings.Count(inner, "<p>") == 1 {
			inner = strings.TrimSuffix(strings.TrimPrefix(inner, "<p>"), "</p>")
		}
		b.WriteString("<li>")
		b.WriteString(inner)
		b.WriteString("</li>\n")
	}

	b.WriteString("</" + tag + ">\n")
	return i
}

func isSameListItem(raw string, ordered bool, baseIndent int) bool {
	if ordered {
		m := olItemRe.FindStringSubmatch(raw)
		return len(m) == 4 && len(m[1]) == baseIndent
	}
	m := ulItemRe.FindStringSubmatch(raw)
	return len(m) == 3 && len(m[1]) == baseIndent
}

func leadingSpaces(s string) int {
	n := 0
	for _, r := range s {
		if r == ' ' {
			n++
		} else if r == '\t' {
			n += 4
		} else {
			break
		}
	}
	return n
}

func trimLeadingSpaces(s string, maxStrip int) string {
	stripped := 0
	idx := 0
	for idx < len(s) && stripped < maxStrip {
		if s[idx] == ' ' {
			stripped++
			idx++
		} else if s[idx] == '\t' {
			stripped += 4
			idx++
		} else {
			break
		}
	}
	return s[idx:]
}

func formatInline(s, langRel string) string {
	var tokens []string
	putToken := func(htmlSnippet string) string {
		tok := "\x00TOK" + strconv.Itoa(len(tokens)) + "\x00"
		tokens = append(tokens, htmlSnippet)
		return tok
	}

	// 1. Protect double-backtick inline code
	work := doubleCodeRe.ReplaceAllStringFunc(s, func(match string) string {
		inner := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(match, "``"), "``"))
		return putToken("<code>" + html.EscapeString(inner) + "</code>")
	})

	// 2. Protect single-backtick inline code
	work = singleCodeRe.ReplaceAllStringFunc(work, func(match string) string {
		inner := strings.TrimSuffix(strings.TrimPrefix(match, "`"), "`")
		return putToken("<code>" + html.EscapeString(inner) + "</code>")
	})

	// 3. Protect safe inline HTML tags (<br>, <sub>, <sup>)
	work = brTagRe.ReplaceAllStringFunc(work, func(_ string) string {
		return putToken("<br />")
	})
	work = subTagRe.ReplaceAllStringFunc(work, func(match string) string {
		m := subTagRe.FindStringSubmatch(match)
		return putToken("<sub>" + html.EscapeString(m[1]) + "</sub>")
	})
	work = supTagRe.ReplaceAllStringFunc(work, func(match string) string {
		m := supTagRe.FindStringSubmatch(match)
		return putToken("<sup>" + html.EscapeString(m[1]) + "</sup>")
	})

	// 4. Version references: [[Go 1.18](/Appendix/language_versions.html#go-118)]
	work = versionBadgeRe.ReplaceAllStringFunc(work, func(match string) string {
		m := versionBadgeRe.FindStringSubmatch(match)
		href := rewriteURL(m[2], langRel)
		return putToken(`<a class="version-ref" href="` + html.EscapeString(href) + `">` + html.EscapeString(m[1]) + `</a>`)
	})

	// 5. Standard Markdown links
	work = mdLinkRe.ReplaceAllStringFunc(work, func(match string) string {
		m := mdLinkRe.FindStringSubmatch(match)
		linkText := formatTextStyles(html.EscapeString(m[1]))
		href := rewriteURL(m[2], langRel)
		if strings.HasPrefix(href, "http://") || strings.HasPrefix(href, "https://") {
			return putToken(`<a href="` + html.EscapeString(href) + `" target="_blank" rel="noopener noreferrer">` + linkText + `</a>`)
		}
		return putToken(`<a href="` + html.EscapeString(href) + `">` + linkText + `</a>`)
	})

	// 6. Escape remaining text and apply bold/italic
	escaped := html.EscapeString(work)
	escaped = formatTextStyles(escaped)

	// 7. Restore placeholders (loop in case link text held inline code tokens)
	for i := len(tokens) - 1; i >= 0; i-- {
		escaped = strings.ReplaceAll(escaped, "\x00TOK"+strconv.Itoa(i)+"\x00", tokens[i])
	}
	return escaped
}

func formatTextStyles(s string) string {
	s = boldRe.ReplaceAllString(s, "<strong>$1</strong>")
	s = italicRe.ReplaceAllString(s, "<em>$1</em>")
	return s
}

func rewriteURL(rawURL, langRel string) string {
	if rawURL == "" || strings.HasPrefix(rawURL, "#") || strings.HasPrefix(rawURL, "http://") || strings.HasPrefix(rawURL, "https://") || strings.HasPrefix(rawURL, "mailto:") {
		return rawURL
	}
	if strings.HasPrefix(rawURL, "/") {
		pathPart := rawURL
		frag := ""
		if idx := strings.IndexByte(rawURL, '#'); idx >= 0 {
			pathPart = rawURL[:idx]
			frag = rawURL[idx:]
		}
		trimmed := strings.TrimPrefix(pathPart, "/")
		if trimmed == "" {
			return langRel + "index.html" + frag
		}
		if strings.HasSuffix(trimmed, "/") {
			return langRel + trimmed + "index.html" + frag
		}
		if trimmed == "GLOSSARY.md" {
			return langRel + "glossary.html" + frag
		}
		if trimmed == "SUMMARY.md" {
			return langRel + "index.html" + frag
		}
		if strings.HasSuffix(trimmed, ".md") {
			return langRel + mdToOutRel(trimmed) + frag
		}
		return langRel + trimmed + frag
	}
	// Relative .md links (e.g. from README.md)
	pathPart := rawURL
	frag := ""
	if idx := strings.IndexByte(rawURL, '#'); idx >= 0 {
		pathPart = rawURL[:idx]
		frag = rawURL[idx:]
	}
	if pathPart == "GLOSSARY.md" {
		return "glossary.html" + frag
	}
	if pathPart == "SUMMARY.md" {
		return "index.html" + frag
	}
	if strings.HasSuffix(pathPart, ".md") {
		return encodeURLRel(mdToOutRel(pathPart)) + frag
	}
	return rawURL
}
