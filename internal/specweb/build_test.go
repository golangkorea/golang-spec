package specweb

import (
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestParseSummaryCounts(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, lang := range []string{"ko", "en"} {
		book, err := ParseSummary(lang, filepath.Join(root, lang, "SUMMARY.md"))
		if err != nil {
			t.Fatalf("ParseSummary(%s): %v", lang, err)
		}
		// 1 README + 127 spec sections = 128 pages
		if len(book.Pages) != 128 {
			t.Fatalf("%s: expected 128 pages, got %d", lang, len(book.Pages))
		}
	}
}

func TestRenderMarkdownEdgeCases(t *testing.T) {
	md := "# [Title](#title)\n\n" +
		"Raw string `` `foo` `` and badge [[Go 1.18](/Appendix/language_versions.html#go-118)] and <script>alert(1)</script>.\n\n" +
		"## [Sub](#sub)\n\n" +
		"1. First item\n\n" +
		"   ```go\n" +
		"   x := 1\n" +
		"   ```\n\n" +
		"<pre class=\"ebnf\">\n" +
		"<a id=\"Type\">Type</a> = <a href=\"/Types/#TypeName\">TypeName</a> .\n" +
		"</pre>\n"

	doc := RenderMarkdown(md, "../")
	if doc.Title != "Title" {
		t.Fatalf("unexpected title: %q", doc.Title)
	}
	if len(doc.Headings) != 1 || doc.Headings[0].ID != "sub" {
		t.Fatalf("unexpected headings: %+v", doc.Headings)
	}
	checks := []string{
		`<code>` + "`foo`" + `</code>`,
		`<a class="version-badge" href="../Appendix/language_versions.html#go-118">Go 1.18</a>`,
		`&lt;script&gt;alert(1)&lt;/script&gt;`,
		`<ol>`,
		`<code class="language-go">x := 1`,
		`href="../Types/index.html#TypeName"`,
	}
	for _, want := range checks {
		if !strings.Contains(doc.HTML, want) {
			t.Errorf("rendered HTML missing %q\nGot:\n%s", want, doc.HTML)
		}
	}
}

func TestBuildAndVerifyAllInternalLinks(t *testing.T) {
	root := filepath.Join("..", "..")
	out := t.TempDir()

	if err := Build(root, out, "https://golangkorea.github.io/golang-spec/"); err != nil {
		t.Fatalf("Build failed: %v", err)
	}

	requiredFiles := []string{
		"index.html",
		"404.html",
		".nojekyll",
		"robots.txt",
		"sitemap.xml",
		"search-ko.json",
		"search-en.json",
		filepath.Join("ko", "index.html"),
		filepath.Join("ko", "glossary.html"),
		filepath.Join("en", "index.html"),
		filepath.Join("en", "glossary.html"),
		filepath.Join("ko", "Built-in functions", "making_slices,_maps_and_channels.html"),
		filepath.Join("en", "Types", "interface_types.html"),
	}
	for _, rel := range requiredFiles {
		if _, err := os.Stat(filepath.Join(out, rel)); err != nil {
			t.Errorf("expected output file %s: %v", rel, err)
		}
	}

	hrefRe := regexp.MustCompile(`href="([^"]+)"`)
	generatedFiles := make(map[string]struct{})
	var htmlFiles []string
	err := filepath.WalkDir(out, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(out, path)
		if err != nil {
			return err
		}
		generatedFiles[filepath.ToSlash(rel)] = struct{}{}
		if strings.HasSuffix(path, ".html") {
			htmlFiles = append(htmlFiles, path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk output: %v", err)
	}
	if len(htmlFiles) < 258 {
		t.Fatalf("expected at least 258 html files, got %d", len(htmlFiles))
	}

	scriptRe := regexp.MustCompile(`(?s)<script.*?</script>`)
	for _, path := range htmlFiles {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		// Strip script tags so JS template helpers are not crawled as links
		content := scriptRe.ReplaceAllString(string(raw), "")
		dir := filepath.Dir(path)
		for _, m := range hrefRe.FindAllStringSubmatch(content, -1) {
			href := m[1]
			if href == "" || strings.HasPrefix(href, "#") || strings.HasPrefix(href, "http://") || strings.HasPrefix(href, "https://") {
				continue
			}
			pathPart, _, _ := strings.Cut(href, "#")
			if pathPart == "" {
				continue
			}
			decoded, err := url.PathUnescape(pathPart)
			if err != nil {
				t.Errorf("%s: invalid URL escape in %q: %v", path, href, err)
				continue
			}
			target := filepath.Clean(filepath.Join(dir, filepath.FromSlash(decoded)))
			relTarget, err := filepath.Rel(out, target)
			if err != nil {
				t.Errorf("%s: rel target %q: %v", path, href, err)
				continue
			}
			slashTarget := filepath.ToSlash(relTarget)
			if _, ok := generatedFiles[slashTarget]; !ok {
				// Allow directory links if index.html exists in generatedFiles
				dirIndex := strings.TrimSuffix(slashTarget, "/") + "/index.html"
				if _, okDir := generatedFiles[dirIndex]; !okDir {
					t.Errorf("%s: broken or case-mismatched link %q -> %s", path, href, slashTarget)
				}
			}
		}
	}
}
