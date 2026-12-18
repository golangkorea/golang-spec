package specweb

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"strings"
)

//go:embed templates/*.html
var templateFS embed.FS

const defaultBaseURL = "https://golangkorea.github.io/golang-spec/"

type searchRecord struct {
	Title    string   `json:"title"`
	Chapter  string   `json:"chapter"`
	URL      string   `json:"url"`
	Snippet  string   `json:"snippet"`
	Headings []string `json:"headings,omitempty"`
}

type homeChapterCard struct {
	Number      int
	Title       string
	EnglishName string
	URL         string
	Count       int
	Preview     []*Page
}

type templateData struct {
	Lang           string
	IsKorean       bool
	PageTitle      string
	Description    string
	Canonical      string
	RootRel        string
	LangRel        string
	SpecVersion    string
	Book           *Book
	Page           *Page
	AltLangURL     string
	AltLangLabel   string
	GlossaryURL    string
	ContentHTML    template.HTML
	Headings       []Heading
	Chapters       []homeChapterCard
	TotalSections  int
	GlossaryItems  []GlossaryEntry
	EditGitHubURL  string
	SearchJSONPath string
}

// Build generates the complete static Go Language Specification website into outDir.
func Build(rootDir, outDir, baseURL string) error {
	if strings.TrimSpace(baseURL) == "" {
		baseURL = defaultBaseURL
	}
	if !strings.HasSuffix(baseURL, "/") {
		baseURL += "/"
	}

	koBook, err := ParseSummary("ko", filepath.Join(rootDir, "ko", "SUMMARY.md"))
	if err != nil {
		return err
	}
	enBook, err := ParseSummary("en", filepath.Join(rootDir, "en", "SUMMARY.md"))
	if err != nil {
		return err
	}

	koGlossary, err := ParseGlossary(filepath.Join(rootDir, "ko", "GLOSSARY.md"))
	if err != nil {
		return err
	}
	enGlossary, err := ParseGlossary(filepath.Join(rootDir, "en", "GLOSSARY.md"))
	if err != nil {
		return err
	}

	if err := os.RemoveAll(outDir); err != nil {
		return fmt.Errorf("clean output dir: %w", err)
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return fmt.Errorf("create output dir: %w", err)
	}

	funcs := template.FuncMap{
		"add": func(a, b int) int { return a + b },
		"isCurrentChapter": func(ch Chapter, p *Page) bool {
			if p == nil {
				return false
			}
			if ch.Page.RelMD == p.RelMD {
				return true
			}
			for _, child := range ch.Children {
				if child.RelMD == p.RelMD {
					return true
				}
			}
			return false
		},
	}

	homeTmpl, err := template.New("home.html").Funcs(funcs).ParseFS(templateFS, "templates/home.html", "templates/partials.html")
	if err != nil {
		return fmt.Errorf("parse home template: %w", err)
	}
	pageTmpl, err := template.New("page.html").Funcs(funcs).ParseFS(templateFS, "templates/page.html", "templates/partials.html")
	if err != nil {
		return fmt.Errorf("parse page template: %w", err)
	}
	glossaryTmpl, err := template.New("glossary.html").Funcs(funcs).ParseFS(templateFS, "templates/glossary.html", "templates/partials.html")
	if err != nil {
		return fmt.Errorf("parse glossary template: %w", err)
	}
	notFoundTmpl, err := template.New("404.html").Funcs(funcs).ParseFS(templateFS, "templates/404.html", "templates/partials.html")
	if err != nil {
		return fmt.Errorf("parse 404 template: %w", err)
	}

	// Build home chapter cards from koBook (skipping README.md at index 0)
	var cards []homeChapterCard
	enChaptersByRel := make(map[string]string)
	for _, ch := range enBook.Chapters {
		enChaptersByRel[ch.Page.RelMD] = ch.Page.Title
	}
	num := 0
	for _, ch := range koBook.Chapters {
		if ch.Page.IsRoot {
			continue
		}
		num++
		preview := ch.Children
		if len(preview) > 5 {
			preview = preview[:5]
		}
		cards = append(cards, homeChapterCard{
			Number:      num,
			Title:       ch.Page.Title,
			EnglishName: enChaptersByRel[ch.Page.RelMD],
			URL:         "ko/" + ch.Page.URLRel,
			Count:       1 + len(ch.Children),
			Preview:     preview,
		})
	}

	totalSections := len(koBook.Pages) - 1
	if totalSections < 0 {
		totalSections = len(koBook.Pages)
	}

	// Render landing index.html
	homeData := templateData{
		Lang:           "ko",
		IsKorean:       true,
		PageTitle:      "Go 프로그래밍 언어 명세 (Go 1.27 한국어판) — GDG Golang Korea",
		Description:    "Go 1.27 공식 언어 명세(The Go Programming Language Specification)의 한국어/영문 대조 웹 뷰어",
		Canonical:      baseURL,
		RootRel:        "./",
		LangRel:        "./ko/",
		SpecVersion:    "go1.27",
		Book:           koBook,
		Chapters:       cards,
		TotalSections:  totalSections,
		GlossaryURL:    "ko/glossary.html",
		SearchJSONPath: "search-ko.json",
	}
	if err := executeToFile(homeTmpl, "home.html", filepath.Join(outDir, "index.html"), homeData); err != nil {
		return err
	}

	var sitemapURLs []string
	sitemapURLs = append(sitemapURLs, baseURL)

	// Render both language editions
	editions := []struct {
		book     *Book
		other    *Book
		glossary []GlossaryEntry
	}{
		{book: koBook, other: enBook, glossary: koGlossary},
		{book: enBook, other: koBook, glossary: enGlossary},
	}

	for _, ed := range editions {
		searchRecords := make([]searchRecord, 0, len(ed.book.Pages))
		isKo := ed.book.Lang == "ko"

		for _, p := range ed.book.Pages {
			srcPath := filepath.Join(rootDir, ed.book.Lang, filepath.FromSlash(p.RelMD))
			rawMD, err := os.ReadFile(srcPath)
			if err != nil {
				return fmt.Errorf("read %s: %w", srcPath, err)
			}

			rendered := RenderMarkdown(string(rawMD), p.LangRel)

			altURL := p.RootRel + ed.other.Lang + "/" + p.URLRel
			if otherPage, ok := ed.other.ByRelMD[p.RelMD]; ok {
				altURL = p.RootRel + ed.other.Lang + "/" + otherPage.URLRel
			}
			altLabel := "English"
			if !isKo {
				altLabel = "한국어"
			}

			pageTitle := p.Title + " — Go 1.27 언어 명세"
			if !isKo {
				pageTitle = p.Title + " — Go 1.27 Language Specification"
			}
			if p.IsRoot {
				if isKo {
					pageTitle = "소개 및 참여 안내 — Go 1.27 언어 명세"
				} else {
					pageTitle = "Introduction & Contributing — Go 1.27 Language Specification"
				}
			}

			data := templateData{
				Lang:           ed.book.Lang,
				IsKorean:       isKo,
				PageTitle:      pageTitle,
				Description:    ExtractPlainText(string(rawMD)),
				Canonical:      baseURL + ed.book.Lang + "/" + p.URLRel,
				RootRel:        p.RootRel,
				LangRel:        p.LangRel,
				SpecVersion:    "go1.27",
				Book:           ed.book,
				Page:           p,
				AltLangURL:     altURL,
				AltLangLabel:   altLabel,
				GlossaryURL:    p.LangRel + "glossary.html",
				ContentHTML:    template.HTML(rendered.HTML),
				Headings:       rendered.Headings,
				EditGitHubURL:  "https://github.com/golangkorea/golang-spec/edit/master/" + ed.book.Lang + "/" + encodeURLRel(p.RelMD),
				SearchJSONPath: p.RootRel + "search-" + ed.book.Lang + ".json",
			}

			outPath := filepath.Join(outDir, ed.book.Lang, filepath.FromSlash(p.OutRel))
			if err := executeToFile(pageTmpl, "page.html", outPath, data); err != nil {
				return err
			}

			sitemapURLs = append(sitemapURLs, data.Canonical)

			var headingTitles []string
			for _, h := range rendered.Headings {
				headingTitles = append(headingTitles, h.Title)
			}
			searchRecords = append(searchRecords, searchRecord{
				Title:    p.Title,
				Chapter:  p.ChapterTitle,
				URL:      ed.book.Lang + "/" + p.URLRel,
				Snippet:  data.Description,
				Headings: headingTitles,
			})
		}

		// Render glossary page
		altGlossaryURL := "../" + ed.other.Lang + "/glossary.html"
		altLabel := "English"
		glossaryTitle := "용어집 (Glossary) — Go 1.27 언어 명세"
		if !isKo {
			altLabel = "한국어"
			glossaryTitle = "Glossary — Go 1.27 Language Specification"
		}
		gData := templateData{
			Lang:           ed.book.Lang,
			IsKorean:       isKo,
			PageTitle:      glossaryTitle,
			Description:    glossaryTitle,
			Canonical:      baseURL + ed.book.Lang + "/glossary.html",
			RootRel:        "../",
			LangRel:        "./",
			SpecVersion:    "go1.27",
			Book:           ed.book,
			AltLangURL:     altGlossaryURL,
			AltLangLabel:   altLabel,
			GlossaryURL:    "glossary.html",
			GlossaryItems:  ed.glossary,
			EditGitHubURL:  "https://github.com/golangkorea/golang-spec/edit/master/" + ed.book.Lang + "/GLOSSARY.md",
			SearchJSONPath: "../search-" + ed.book.Lang + ".json",
		}
		if err := executeToFile(glossaryTmpl, "glossary.html", filepath.Join(outDir, ed.book.Lang, "glossary.html"), gData); err != nil {
			return err
		}

		// Write search JSON
		jsonBytes, err := json.Marshal(searchRecords)
		if err != nil {
			return fmt.Errorf("marshal search-%s.json: %w", ed.book.Lang, err)
		}
		if err := os.WriteFile(filepath.Join(outDir, "search-"+ed.book.Lang+".json"), jsonBytes, 0o644); err != nil {
			return fmt.Errorf("write search-%s.json: %w", ed.book.Lang, err)
		}
	}

	// Render 404.html (use rootRel "/" fallback or base path via relative home link)
	notFoundData := templateData{
		Lang:        "ko",
		IsKorean:    true,
		PageTitle:   "페이지를 찾을 수 없습니다 — Go 1.27 언어 명세",
		Description: "요청하신 페이지를 찾을 수 없습니다.",
		Canonical:   baseURL,
		RootRel:     "./",
		SpecVersion: "go1.27",
	}
	if err := executeToFile(notFoundTmpl, "404.html", filepath.Join(outDir, "404.html"), notFoundData); err != nil {
		return err
	}

	if err := os.WriteFile(filepath.Join(outDir, ".nojekyll"), []byte(""), 0o644); err != nil {
		return fmt.Errorf("write .nojekyll: %w", err)
	}

	robots := fmt.Sprintf("User-agent: *\nAllow: /\n\nSitemap: %ssitemap.xml\n", baseURL)
	if err := os.WriteFile(filepath.Join(outDir, "robots.txt"), []byte(robots), 0o644); err != nil {
		return fmt.Errorf("write robots.txt: %w", err)
	}

	var sm strings.Builder
	sm.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	sm.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	for _, u := range sitemapURLs {
		sm.WriteString("  <url><loc>" + template.HTMLEscapeString(u) + "</loc></url>\n")
	}
	sm.WriteString("</urlset>\n")
	if err := os.WriteFile(filepath.Join(outDir, "sitemap.xml"), []byte(sm.String()), 0o644); err != nil {
		return fmt.Errorf("write sitemap.xml: %w", err)
	}

	return nil
}

func executeToFile(tmpl *template.Template, name, outPath string, data templateData) error {
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return fmt.Errorf("mkdir for %s: %w", outPath, err)
	}
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, name, data); err != nil {
		return fmt.Errorf("execute template %s for %s: %w", name, outPath, err)
	}
	if err := os.WriteFile(outPath, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", outPath, err)
	}
	return nil
}
