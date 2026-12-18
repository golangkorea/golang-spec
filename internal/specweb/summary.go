package specweb

import (
	"fmt"
	"net/url"
	"os"
	"path"
	"regexp"
	"strings"
)

var summaryItemRe = regexp.MustCompile(`^(\s*)[*-]\s+\[([^\]]+)\]\(([^)]+)\)\s*$`)

// Page represents a single Markdown document in SUMMARY.md.
type Page struct {
	Lang         string
	Title        string
	ChapterTitle string
	RelMD        string // e.g. "Types/interface_types.md" or "README.md"
	OutRel       string // e.g. "Types/interface_types.html" or "index.html"
	URLRel       string // URL-encoded path relative to "<lang>/"
	LangRel      string // "./" or "../" back to "<lang>/"
	RootRel      string // "../" or "../../" back to dist root
	IsChapter    bool
	IsRoot       bool
	Prev         *Page
	Next         *Page
	Index        int
}

// Chapter groups a top-level h2 section and its h3 subsections for sidebar navigation.
type Chapter struct {
	Page     *Page
	Children []*Page
}

// Book represents one language edition ("ko" or "en") of the specification.
type Book struct {
	Lang     string
	Pages    []*Page
	Chapters []Chapter
	ByRelMD  map[string]*Page
}

// ParseSummary loads and parses <langDir>/SUMMARY.md into an ordered Book.
func ParseSummary(lang, summaryPath string) (*Book, error) {
	data, err := os.ReadFile(summaryPath)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", summaryPath, err)
	}

	book := &Book{
		Lang:    lang,
		ByRelMD: make(map[string]*Page),
	}

	var curChapter *Chapter
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	for _, line := range lines {
		m := summaryItemRe.FindStringSubmatch(line)
		if len(m) != 4 {
			continue
		}
		indent := len(m[1])
		title := strings.TrimSpace(m[2])
		relMD := path.Clean(strings.TrimSpace(m[3]))
		if !strings.HasSuffix(relMD, ".md") {
			continue
		}

		outRel := mdToOutRel(relMD)
		urlRel := encodeURLRel(outRel)
		langRel := "./"
		rootRel := "../"
		if strings.Contains(outRel, "/") {
			langRel = "../"
			rootRel = "../../"
		}

		isRoot := relMD == "README.md"
		isChapter := indent == 0 && !isRoot
		chapterTitle := title
		if !isChapter && !isRoot && curChapter != nil {
			chapterTitle = curChapter.Page.Title
		}

		p := &Page{
			Lang:         lang,
			Title:        title,
			ChapterTitle: chapterTitle,
			RelMD:        relMD,
			OutRel:       outRel,
			URLRel:       urlRel,
			LangRel:      langRel,
			RootRel:      rootRel,
			IsChapter:    isChapter,
			IsRoot:       isRoot,
			Index:        len(book.Pages),
		}
		book.Pages = append(book.Pages, p)
		book.ByRelMD[relMD] = p

		if indent == 0 {
			book.Chapters = append(book.Chapters, Chapter{Page: p})
			curChapter = &book.Chapters[len(book.Chapters)-1]
		} else if curChapter != nil {
			curChapter.Children = append(curChapter.Children, p)
		}
	}

	if len(book.Pages) == 0 {
		return nil, fmt.Errorf("no pages parsed from %s", summaryPath)
	}

	for i := range book.Pages {
		if i > 0 {
			book.Pages[i].Prev = book.Pages[i-1]
		}
		if i+1 < len(book.Pages) {
			book.Pages[i].Next = book.Pages[i+1]
		}
	}

	return book, nil
}

func mdToOutRel(relMD string) string {
	if relMD == "README.md" {
		return "index.html"
	}
	if strings.HasSuffix(relMD, "/README.md") {
		return strings.TrimSuffix(relMD, "README.md") + "index.html"
	}
	return strings.TrimSuffix(relMD, ".md") + ".html"
}

func encodeURLRel(outRel string) string {
	parts := strings.Split(outRel, "/")
	for i, part := range parts {
		parts[i] = escapePathSegment(part)
	}
	return strings.Join(parts, "/")
}

func escapePathSegment(seg string) string {
	// Keep commas unescaped to match GitBook / existing link conventions (making_slices,_maps_and_channels.html)
	escaped := url.PathEscape(seg)
	return strings.ReplaceAll(escaped, "%2C", ",")
}
