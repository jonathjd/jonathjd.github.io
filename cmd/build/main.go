package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"flag"
	"fmt"
	stdhtml "html"
	"html/template"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
	"gopkg.in/yaml.v3"
)

// Content types
type Article struct {
	Title       string        `yaml:"title"`
	Date        string        `yaml:"date"`
	Description string        `yaml:"description"`
	Tags        []string      `yaml:"tags"`
	Category    string        `yaml:"category"` // "technical" (default) or "personal"
	Draft       bool          `yaml:"draft"`
	Cat         Category      `yaml:"-"`
	Slug        string        `yaml:"-"`
	Content     template.HTML `yaml:"-"`
	ParsedDate  time.Time     `yaml:"-"`
	URL         string        `yaml:"-"`
	TagLinks    []Tag         `yaml:"-"`
	Headings    []Heading     `yaml:"-"`
	ReadMinutes int           `yaml:"-"`
}

// Heading is one entry in an article's table of contents.
type Heading struct {
	ID    string
	Title string
	Depth int // relative to the shallowest heading in the article, 0 or 1
}

type Tag struct {
	Name  string
	Slug  string
	URL   string
	Count int
}

type NewsItem struct {
	Date       string        `yaml:"date"`
	Content    template.HTML `yaml:"-"`
	ParsedDate time.Time     `yaml:"-"`
}

type CVSection struct {
	Title   string    `yaml:"title"`
	Entries []CVEntry `yaml:"entries"`
}

type CVEntry struct {
	Title       string `yaml:"title"`
	Institution string `yaml:"institution"`
	Location    string `yaml:"location"`
	Date        string `yaml:"date"`
	Description string `yaml:"description"`
}

type CV struct {
	Name     string      `yaml:"name"`
	Title    string      `yaml:"title"`
	Email    string      `yaml:"email"`
	Website  string      `yaml:"website"`
	Github   string      `yaml:"github"`
	LinkedIn string      `yaml:"linkedin"`
	Headshot string      `yaml:"headshot"`
	Bio      string      `yaml:"bio"`
	Sections []CVSection `yaml:"sections"`
}

type SiteConfig struct {
	Title       string `yaml:"title"`
	Author      string `yaml:"author"`
	Description string `yaml:"description"`
	BaseURL     string `yaml:"base_url"`
	// XPNamespace is the counter namespace for article XP. Set it to "off"
	// to disable the XP widget entirely.
	XPNamespace string `yaml:"xp_namespace"`
}

// defaultXPNamespace is used when config.yaml doesn't set xp_namespace.
const defaultXPNamespace = "jonathjd-github-io"

// Category is a top-level grouping of writings, each with its own nav tab.
type Category struct {
	Slug     string
	Short    string // e.g. "Technical"
	Name     string // e.g. "Technical Writings"
	URL      string
	Articles []Article
}

// categoryDefs lists the writing categories in nav order. Articles without a
// category frontmatter field fall into defaultCategory.
var categoryDefs = []struct{ Slug, Short string }{
	{"technical", "Technical"},
	{"personal", "Personal"},
}

const defaultCategory = "technical"

type Site struct {
	Config     SiteConfig
	Articles   []Article
	Categories []Category
	News       []NewsItem
	CV         CV
	Tags       []Tag
}

// category looks up a category by slug; empty means the default.
func (s *Site) category(slug string) (Category, bool) {
	slug = strings.ToLower(strings.TrimSpace(slug))
	if slug == "" {
		slug = defaultCategory
	}
	for _, c := range s.Categories {
		if c.Slug == slug {
			return c, true
		}
	}
	return Category{}, false
}

func newCategories() []Category {
	cats := make([]Category, 0, len(categoryDefs))
	for _, d := range categoryDefs {
		cats = append(cats, Category{
			Slug:  d.Slug,
			Short: d.Short,
			Name:  d.Short + " Writings",
			URL:   "/writings/" + d.Slug + "/",
		})
	}
	return cats
}

// XPEnabled reports whether the XP widget should be rendered.
func (s *Site) XPEnabled() bool {
	return s.Config.XPNamespace != "" && s.Config.XPNamespace != "off"
}

// RSS types
type RSS struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	Channel RSSChannel `xml:"channel"`
}

type RSSChannel struct {
	Title       string    `xml:"title"`
	Link        string    `xml:"link"`
	Description string    `xml:"description"`
	Items       []RSSItem `xml:"item"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	Category    string `xml:"category,omitempty"`
	PubDate     string `xml:"pubDate"`
}

// Leading whitespace and CRLF line endings are tolerated.
var frontmatterRegex = regexp.MustCompile(`(?s)^\s*---\r?\n(.+?)\r?\n---\r?\n(.*)$`)

func main() {
	serve := flag.Bool("serve", false, "Start a local development server")
	port := flag.String("port", "8080", "Port for development server")
	flag.Parse()

	if err := build(); err != nil {
		fmt.Fprintf(os.Stderr, "Build error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("✓ Site built successfully → output/")

	if *serve {
		fmt.Printf("Starting server at http://localhost:%s\n", *port)
		startServer(*port)
	}
}

func build() error {
	site := &Site{Categories: newCategories()}

	// Load config
	if err := loadConfig(site); err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	// Load content
	if err := loadArticles(site); err != nil {
		return fmt.Errorf("loading articles: %w", err)
	}
	if err := loadNews(site); err != nil {
		return fmt.Errorf("loading news: %w", err)
	}
	if err := loadCV(site); err != nil {
		return fmt.Errorf("loading CV: %w", err)
	}

	// Must run before rendering: templates receive copies of the articles
	buildTags(site)
	buildCategories(site)

	// Clean and create output directory
	os.RemoveAll("output")
	os.MkdirAll("output/articles", 0755)
	os.MkdirAll("output/tags", 0755)
	for _, c := range site.Categories {
		os.MkdirAll("output/writings/"+c.Slug, 0755)
	}

	// Load templates
	tmpl, err := loadTemplates()
	if err != nil {
		return fmt.Errorf("loading templates: %w", err)
	}

	// Render pages
	if err := renderIndex(site, tmpl); err != nil {
		return fmt.Errorf("rendering index: %w", err)
	}
	if err := renderArticles(site, tmpl); err != nil {
		return fmt.Errorf("rendering articles: %w", err)
	}
	if err := renderWritings(site, tmpl); err != nil {
		return fmt.Errorf("rendering writings: %w", err)
	}
	if err := renderCategories(site, tmpl); err != nil {
		return fmt.Errorf("rendering categories: %w", err)
	}
	if err := renderRedirect("output/articles/index.html", "/writings/"); err != nil {
		return fmt.Errorf("rendering /articles/ redirect: %w", err)
	}
	if err := renderTagPages(site, tmpl); err != nil {
		return fmt.Errorf("rendering tag pages: %w", err)
	}
	if err := renderTagIndex(site, tmpl); err != nil {
		return fmt.Errorf("rendering tag index: %w", err)
	}
	if err := renderCV(site, tmpl); err != nil {
		return fmt.Errorf("rendering CV: %w", err)
	}
	if err := renderRSS(site); err != nil {
		return fmt.Errorf("rendering RSS: %w", err)
	}

	// Copy static files
	if err := copyStatic(); err != nil {
		return fmt.Errorf("copying static files: %w", err)
	}

	return nil
}

func loadConfig(site *Site) error {
	data, err := os.ReadFile("config.yaml")
	if err != nil {
		if !os.IsNotExist(err) {
			return err
		}
		// Default config
		site.Config = SiteConfig{
			Title:       "Jons Website",
			Author:      "Jonathan Dickinson",
			Description: "Personal website",
			BaseURL:     "https://jonathjd.github.io",
		}
	} else if err := yaml.Unmarshal(data, &site.Config); err != nil {
		return err
	}

	if site.Config.XPNamespace == "" {
		site.Config.XPNamespace = defaultXPNamespace
	}
	return nil
}

func loadArticles(site *Site) error {
	entries, err := os.ReadDir("content/articles")
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	md := goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
			extension.Typographer,
			// Build-time syntax highlighting via Chroma. Colors come from
			// CSS classes (.chroma ...) in style.css, so they follow the
			// site palette and dark mode.
			highlighting.NewHighlighting(
				highlighting.WithFormatOptions(chromahtml.WithClasses(true)),
			),
		),
		goldmark.WithParserOptions(parser.WithAutoHeadingID()),
		goldmark.WithRendererOptions(html.WithUnsafe()),
	)

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}

		data, err := os.ReadFile(filepath.Join("content/articles", entry.Name()))
		if err != nil {
			return err
		}

		article, err := parseArticle(data, md)
		if err != nil {
			return fmt.Errorf("parsing %s: %w", entry.Name(), err)
		}

		if article.Draft {
			continue
		}

		if article.ParsedDate.IsZero() {
			warn("%s: unparseable date %q (want YYYY-MM-DD)", entry.Name(), article.Date)
		}

		cat, ok := site.category(article.Category)
		if !ok {
			var valid []string
			for _, c := range site.Categories {
				valid = append(valid, c.Slug)
			}
			return fmt.Errorf("%s: unknown category %q (want one of: %s)",
				entry.Name(), article.Category, strings.Join(valid, ", "))
		}
		article.Category = cat.Slug
		article.Cat = cat

		article.Slug = strings.TrimSuffix(entry.Name(), ".md")
		article.URL = "/articles/" + article.Slug + ".html"
		site.Articles = append(site.Articles, article)
	}

	// Sort by date, newest first
	sort.Slice(site.Articles, func(i, j int) bool {
		return site.Articles[i].ParsedDate.After(site.Articles[j].ParsedDate)
	})

	return nil
}

// katexSnippet loads KaTeX from a CDN and typesets display math. It is only
// appended to articles that contain math.
const katexSnippet = `
<link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/katex@0.16.11/dist/katex.min.css" />
<script defer src="https://cdn.jsdelivr.net/npm/katex@0.16.11/dist/katex.min.js"></script>
<script defer src="https://cdn.jsdelivr.net/npm/katex@0.16.11/dist/contrib/auto-render.min.js"
    onload="renderMathInElement(document.querySelector('.prose'), {delimiters: [{left: '\\\\[', right: '\\\\]', display: true}]})"></script>
`

var mathRegexp = regexp.MustCompile(`(?s)\$\$(.+?)\$\$`)

// extractMath replaces $$...$$ blocks outside fenced code with placeholders.
func extractMath(src []byte) ([]byte, []string) {
	var blocks []string
	var out []string
	var chunk []string
	inFence := false
	flush := func() {
		text := strings.Join(chunk, "\n")
		chunk = nil
		text = mathRegexp.ReplaceAllStringFunc(text, func(m string) string {
			blocks = append(blocks, strings.TrimSpace(m[2:len(m)-2]))
			return fmt.Sprintf("MATHBLOCKPLACEHOLDER%dX", len(blocks)-1)
		})
		out = append(out, text)
	}
	for _, line := range strings.Split(string(src), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			if !inFence {
				flush()
			}
			inFence = !inFence
			out = append(out, line)
			continue
		}
		if inFence {
			out = append(out, line)
		} else {
			chunk = append(chunk, line)
		}
	}
	flush()
	return []byte(strings.Join(out, "\n")), blocks
}

// restoreMath swaps placeholders for display-math markup KaTeX will render.
func restoreMath(html string, blocks []string) string {
	for i, tex := range blocks {
		token := fmt.Sprintf("MATHBLOCKPLACEHOLDER%dX", i)
		repl := `<div class="math-display">\[` + stdhtml.EscapeString(tex) + `\]</div>`
		html = strings.Replace(html, "<p>"+token+"</p>", repl, 1)
		html = strings.Replace(html, token, repl, 1)
	}
	return html
}

func parseArticle(data []byte, md goldmark.Markdown) (Article, error) {
	var article Article

	matches := frontmatterRegex.FindSubmatch(data)
	if matches == nil {
		return article, fmt.Errorf("invalid frontmatter")
	}

	if err := yaml.Unmarshal(matches[1], &article); err != nil {
		return article, err
	}

	// Pull $$...$$ math out before markdown sees it (it would mangle
	// backslashes and underscores), then put it back as KaTeX markup.
	source, mathBlocks := extractMath(matches[2])

	var buf bytes.Buffer
	if err := md.Convert(source, &buf); err != nil {
		return article, err
	}
	rendered := restoreMath(buf.String(), mathBlocks)
	article.Headings = extractHeadings(rendered)
	article.ReadMinutes = readingTime(rendered)
	if len(mathBlocks) > 0 {
		rendered += katexSnippet
	}
	article.Content = template.HTML(rendered)

	article.ParsedDate, _ = time.Parse("2006-01-02", article.Date)

	return article, nil
}

var (
	headingRegex = regexp.MustCompile(`(?is)<h([1-3]) id="([^"]*)"[^>]*>(.*?)</h[1-3]>`)
	tagRegex     = regexp.MustCompile(`<[^>]+>`)
	nonAlnum     = regexp.MustCompile(`[^a-z0-9]+`)
)

// extractHeadings pulls the table of contents out of rendered article HTML.
// Goldmark's WithAutoHeadingID gives every heading an id to link to. Depth is
// normalized against the shallowest heading present, since some articles start
// at h1 and others at h2.
func extractHeadings(content string) []Heading {
	matches := headingRegex.FindAllStringSubmatch(content, -1)
	if len(matches) == 0 {
		return nil
	}

	type raw struct {
		id, title string
		level     int
	}

	var found []raw
	minLevel := 3

	for _, m := range matches {
		level, _ := strconv.Atoi(m[1])
		title := strings.TrimSpace(stdhtml.UnescapeString(tagRegex.ReplaceAllString(m[3], "")))
		if title == "" || m[2] == "" {
			continue
		}
		if level < minLevel {
			minLevel = level
		}
		found = append(found, raw{id: m[2], title: title, level: level})
	}

	headings := make([]Heading, 0, len(found))
	for _, f := range found {
		depth := f.level - minLevel
		if depth > 1 {
			depth = 1
		}
		headings = append(headings, Heading{ID: f.id, Title: f.title, Depth: depth})
	}

	return headings
}

// readingTime estimates minutes to read at 200 words per minute, rounding up.
func readingTime(content string) int {
	words := len(strings.Fields(tagRegex.ReplaceAllString(content, " ")))
	minutes := (words + 199) / 200
	if minutes < 1 {
		return 1
	}
	return minutes
}

// fileHash returns a short content hash used as a cache-busting query string.
// Returns "" if the file can't be read, which just omits the query.
func fileHash(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])[:8]
}

// assetURL returns the public URL of a file in static/ with a content hash
// appended, so browsers refetch it whenever it changes. Hashes are cached.
func assetURL() func(name string) string {
	cache := map[string]string{}
	return func(name string) string {
		if url, ok := cache[name]; ok {
			return url
		}
		url := "/" + name
		if hash := fileHash(filepath.Join("static", name)); hash != "" {
			url += "?v=" + hash
		}
		cache[name] = url
		return url
	}
}

func slugify(s string) string {
	return strings.Trim(nonAlnum.ReplaceAllString(strings.ToLower(s), "-"), "-")
}

// buildTags collects every tag in use into site.Tags and gives each article the
// linkable version of its own tags. Articles are already sorted newest first.
func buildTags(site *Site) {
	bySlug := map[string]*Tag{}

	for _, article := range site.Articles {
		for _, name := range article.Tags {
			slug := slugify(name)
			if slug == "" {
				continue
			}

			tag, ok := bySlug[slug]
			if !ok {
				tag = &Tag{Name: name, Slug: slug, URL: "/tags/" + slug + ".html"}
				bySlug[slug] = tag
			}
			tag.Count++
		}
	}

	// Second pass, so each article's tags carry the final counts
	for i := range site.Articles {
		for _, name := range site.Articles[i].Tags {
			if tag, ok := bySlug[slugify(name)]; ok {
				site.Articles[i].TagLinks = append(site.Articles[i].TagLinks, *tag)
			}
		}
	}

	for _, tag := range bySlug {
		site.Tags = append(site.Tags, *tag)
	}
	sort.Slice(site.Tags, func(i, j int) bool {
		return site.Tags[i].Name < site.Tags[j].Name
	})
}

// buildCategories fills each category with its articles (newest first). Runs
// after buildTags so the copies carry their tag links.
func buildCategories(site *Site) {
	for i := range site.Categories {
		for _, article := range site.Articles {
			if article.Category == site.Categories[i].Slug {
				site.Categories[i].Articles = append(site.Categories[i].Articles, article)
			}
		}
	}
}

func articlesWithTag(site *Site, slug string) []Article {
	var out []Article
	for _, article := range site.Articles {
		for _, tag := range article.TagLinks {
			if tag.Slug == slug {
				out = append(out, article)
				break
			}
		}
	}
	return out
}

func loadNews(site *Site) error {
	data, err := os.ReadFile("content/news.yaml")
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	var items []struct {
		Date    string `yaml:"date"`
		Content string `yaml:"content"`
	}

	if err := yaml.Unmarshal(data, &items); err != nil {
		return err
	}

	md := goldmark.New(goldmark.WithExtensions(extension.GFM))

	for _, item := range items {
		var buf bytes.Buffer
		if err := md.Convert([]byte(item.Content), &buf); err != nil {
			return fmt.Errorf("news item %s: %w", item.Date, err)
		}

		parsed, err := time.Parse("2006-01-02", item.Date)
		if err != nil {
			warn("news.yaml: unparseable date %q (want YYYY-MM-DD)", item.Date)
		}
		site.News = append(site.News, NewsItem{
			Date:       item.Date,
			Content:    template.HTML(buf.String()),
			ParsedDate: parsed,
		})
	}

	// Sort by date, newest first
	sort.Slice(site.News, func(i, j int) bool {
		return site.News[i].ParsedDate.After(site.News[j].ParsedDate)
	})

	return nil
}

func loadCV(site *Site) error {
	data, err := os.ReadFile("content/cv.yaml")
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return yaml.Unmarshal(data, &site.CV)
}

// Templates are keyed by page name; each is parsed with the shared templates.
type Templates map[string]*template.Template

var pageTemplates = []string{"index", "article", "writings", "category", "cv", "tag", "tags"}

// Templates shared by every page.
var sharedTemplates = []string{"templates/base.html", "templates/partials.html"}

func loadTemplates() (Templates, error) {
	funcMap := template.FuncMap{
		"asset": assetURL(),
		"formatDate": func(t time.Time) string {
			return t.Format("January 2, 2006")
		},
		"shortDate": func(t time.Time) string {
			return t.Format("Jan 2006")
		},
		"year": func() int {
			return time.Now().Year()
		},
		"lower": strings.ToLower,
		// dict builds a map from key/value pairs, for passing several values
		// into a partial: {{template "x" (dict "A" .A "B" true)}}
		"dict": func(kv ...any) (map[string]any, error) {
			if len(kv)%2 != 0 {
				return nil, fmt.Errorf("dict: odd number of arguments")
			}
			m := make(map[string]any, len(kv)/2)
			for i := 0; i < len(kv); i += 2 {
				key, ok := kv[i].(string)
				if !ok {
					return nil, fmt.Errorf("dict: key %v is not a string", kv[i])
				}
				m[key] = kv[i+1]
			}
			return m, nil
		},
	}

	t := Templates{}
	for _, name := range pageTemplates {
		files := append(append([]string{}, sharedTemplates...), "templates/"+name+".html")
		parsed, err := template.New("").Funcs(funcMap).ParseFiles(files...)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		t[name] = parsed
	}
	return t, nil
}

// page is the data passed to every template. Site and Section are always set;
// Section names the nav tab to highlight (a category slug, "cv", ...).
type page map[string]any

func renderPage(tmpl Templates, name, path string, site *Site, section string, data page) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	if data == nil {
		data = page{}
	}
	data["Site"] = site
	data["Section"] = section

	return tmpl[name].ExecuteTemplate(f, "base", data)
}

func renderIndex(site *Site, tmpl Templates) error {
	// Show only recent items on index
	return renderPage(tmpl, "index", "output/index.html", site, "home", page{
		"RecentArticles": take(site.Articles, 2),
		"RecentNews":     take(site.News, 5),
	})
}

func renderArticles(site *Site, tmpl Templates) error {
	for _, article := range site.Articles {
		path := filepath.Join("output/articles", article.Slug+".html")
		if err := renderPage(tmpl, "article", path, site, article.Category, page{"Article": article}); err != nil {
			return err
		}
	}
	return nil
}

// renderWritings renders /writings/, an overview of every category.
func renderWritings(site *Site, tmpl Templates) error {
	return renderPage(tmpl, "writings", "output/writings/index.html", site, "writings", nil)
}

func renderCategories(site *Site, tmpl Templates) error {
	for _, c := range site.Categories {
		path := filepath.Join("output/writings", c.Slug, "index.html")
		if err := renderPage(tmpl, "category", path, site, c.Slug, page{"Category": c}); err != nil {
			return err
		}
	}
	return nil
}

// renderRedirect writes a tiny page that forwards an old URL to a new one.
func renderRedirect(path, to string) error {
	to = stdhtml.EscapeString(to)
	return os.WriteFile(path, []byte(`<!doctype html>
<html lang="en">
<head>
<meta charset="UTF-8" />
<title>Redirecting…</title>
<link rel="canonical" href="`+to+`" />
<meta http-equiv="refresh" content="0; url=`+to+`" />
</head>
<body><p><a href="`+to+`">`+to+`</a></p></body>
</html>
`), 0644)
}

func renderTagPages(site *Site, tmpl Templates) error {
	for _, tag := range site.Tags {
		path := filepath.Join("output/tags", tag.Slug+".html")
		data := page{"Tag": tag, "Articles": articlesWithTag(site, tag.Slug)}
		if err := renderPage(tmpl, "tag", path, site, "tags", data); err != nil {
			return err
		}
	}
	return nil
}

func renderTagIndex(site *Site, tmpl Templates) error {
	return renderPage(tmpl, "tags", "output/tags/index.html", site, "tags", page{"Tags": site.Tags})
}

func renderCV(site *Site, tmpl Templates) error {
	return renderPage(tmpl, "cv", "output/cv.html", site, "cv", page{"CV": site.CV})
}

func renderRSS(site *Site) error {
	var items []RSSItem
	for _, article := range take(site.Articles, 20) {
		items = append(items, RSSItem{
			Title:       article.Title,
			Link:        site.Config.BaseURL + article.URL,
			Description: article.Description,
			Category:    article.Cat.Name,
			PubDate:     article.ParsedDate.Format(time.RFC1123Z),
		})
	}

	rss := RSS{
		Version: "2.0",
		Channel: RSSChannel{
			Title:       site.Config.Title,
			Link:        site.Config.BaseURL,
			Description: site.Config.Description,
			Items:       items,
		},
	}

	f, err := os.Create("output/feed.xml")
	if err != nil {
		return err
	}
	defer f.Close()

	f.WriteString(xml.Header)
	f.WriteString(`<?xml-stylesheet type="text/xsl" href="/feed.xsl"?>` + "\n")
	enc := xml.NewEncoder(f)
	enc.Indent("", "  ")
	return enc.Encode(rss)
}

func copyStatic() error {
	return filepath.Walk("static", func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}

		relPath, _ := filepath.Rel("static", path)
		destPath := filepath.Join("output", relPath)

		os.MkdirAll(filepath.Dir(destPath), 0755)

		src, err := os.Open(path)
		if err != nil {
			return err
		}
		defer src.Close()

		dst, err := os.Create(destPath)
		if err != nil {
			return err
		}
		defer dst.Close()

		_, err = io.Copy(dst, src)
		return err
	})
}

// take returns at most the first n items.
func take[T any](items []T, n int) []T {
	if len(items) < n {
		return items
	}
	return items[:n]
}

func warn(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "warning: "+format+"\n", args...)
}

func startServer(port string) {
	http.Handle("/", http.FileServer(http.Dir("output")))
	http.ListenAndServe(":"+port, nil)
}
