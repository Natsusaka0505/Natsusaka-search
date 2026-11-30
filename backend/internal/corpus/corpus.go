package corpus

import (
	"bytes"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	extensionast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"
	"gopkg.in/yaml.v3"
)

type Chunk struct {
	ID         string    `json:"chunk_id"`
	DocumentID string    `json:"doc_id"`
	Kind       string    `json:"kind"`
	Locale     string    `json:"locale"`
	Slug       string    `json:"slug"`
	Title      string    `json:"title"`
	Section    string    `json:"section"`
	Tags       []string  `json:"tags"`
	Published  string    `json:"published"`
	URL        string    `json:"url"`
	Source     string    `json:"source"`
	Number     int       `json:"chunk_no"`
	Content    string    `json:"content"`
	Embedding  []float32 `json:"embedding,omitempty"`
}

func (c Chunk) EmbeddingText() string {
	if c.Section == "" {
		return c.Title + "\n\n" + c.Content
	}
	return c.Title + "\n" + c.Section + "\n\n" + c.Content
}

type Options struct {
	Root     string
	BaseURL  string
	Strategy string
	MaxChars int
}

type frontmatter struct {
	Visible     *bool    `yaml:"isShow"`
	Title       string   `yaml:"title"`
	Description string   `yaml:"description"`
	Link        string   `yaml:"link"`
	Date        string   `yaml:"date"`
	Tags        []string `yaml:"tags"`
}

func ValidStrategy(strategy string) bool {
	return strategy == "section" || strategy == "document"
}

func Read(options Options) ([]Chunk, error) {
	if !ValidStrategy(options.Strategy) || options.MaxChars < 1 {
		return nil, errors.New("chunk strategy must be section or document, and max chars must be positive")
	}
	base, err := url.Parse(options.BaseURL)
	if err != nil || (base.Scheme != "http" && base.Scheme != "https") ||
		base.Host == "" || base.User != nil || base.RawQuery != "" || base.Fragment != "" {
		return nil, errors.New("base URL must be an HTTP(S) URL without credentials, query or fragment")
	}

	var chunks []Chunk
	seen := make(map[string]string)
	for _, kind := range []string{"posts", "works"} {
		for _, locale := range []string{"zh", "en"} {
			dir := filepath.Join("content", "mdx_page", "mdx_"+kind, locale)
			files, err := os.ReadDir(filepath.Join(options.Root, dir))
			if err != nil {
				return nil, fmt.Errorf("read blog directory %s: %w", dir, err)
			}
			for _, file := range files {
				ext := filepath.Ext(file.Name())
				if !file.Type().IsRegular() || (ext != ".md" && ext != ".mdx") {
					continue
				}
				path := filepath.Join(dir, file.Name())
				input, err := os.ReadFile(filepath.Join(options.Root, path))
				if err != nil {
					return nil, err
				}
				parts, err := parse(options, input, kind, locale, strings.TrimSuffix(file.Name(), ext), path)
				if err != nil {
					return nil, fmt.Errorf("%s: %w", path, err)
				}
				if len(parts) > 0 {
					docID := parts[0].DocumentID
					if previous, exists := seen[docID]; exists {
						return nil, fmt.Errorf("duplicate document %s in %s and %s", docID, previous, path)
					}
					seen[docID] = path
				}
				chunks = append(chunks, parts...)
			}
		}
	}
	return chunks, nil
}

func parse(options Options, input []byte, kind, locale, slug, path string) ([]Chunk, error) {
	meta, body, err := readFrontmatter(input)
	if err != nil {
		return nil, err
	}
	if !*meta.Visible {
		return nil, nil
	}
	if meta.Title == "" || (kind == "posts" && meta.Link == "") || (meta.Link != "" && meta.Link != slug) {
		return nil, errors.New("visible content requires a title and a link matching the filename when present; posts require a link")
	}
	if _, err := time.Parse(time.DateOnly, meta.Date); err != nil {
		return nil, fmt.Errorf("invalid frontmatter date %q: use YYYY-MM-DD", meta.Date)
	}
	pageURL := strings.TrimRight(options.BaseURL, "/")
	if locale != "zh" {
		pageURL += "/" + locale
	}
	pageURL += "/" + kind
	if meta.Link != "" {
		pageURL += "/" + url.PathEscape(meta.Link)
	}
	segments := splitMarkdown(body, options.Strategy, options.MaxChars)
	if len(segments) == 0 && meta.Description != "" {
		segments = []segment{{content: meta.Description}}
	}
	if len(segments) == 0 {
		return nil, errors.New("visible content has no searchable text")
	}

	docID := kind + "/" + locale + "/" + slug
	chunks := make([]Chunk, 0, len(segments))
	for i, part := range segments {
		chunks = append(chunks, Chunk{
			ID: fmt.Sprintf("%s/%04d", docID, i+1), DocumentID: docID,
			Kind: kind, Locale: locale, Slug: slug, Title: meta.Title, Section: part.section,
			Tags: meta.Tags, Published: meta.Date, URL: pageURL, Source: filepath.ToSlash(path),
			Number: i + 1, Content: part.content,
		})
	}
	return chunks, nil
}

func readFrontmatter(input []byte) (frontmatter, []byte, error) {
	lines := bytes.Split(bytes.ReplaceAll(bytes.TrimPrefix(input, []byte("\xef\xbb\xbf")), []byte("\r\n"), []byte("\n")), []byte("\n"))
	if !bytes.Equal(bytes.TrimSpace(lines[0]), []byte("---")) {
		return frontmatter{}, nil, errors.New("missing YAML frontmatter")
	}
	for i := 1; i < len(lines); i++ {
		if !bytes.Equal(bytes.TrimRight(lines[i], " \t"), []byte("---")) {
			continue
		}
		var meta frontmatter
		if err := yaml.Unmarshal(bytes.Join(lines[1:i], []byte("\n")), &meta); err != nil {
			return meta, nil, err
		}
		if meta.Visible == nil {
			return meta, nil, errors.New("missing frontmatter isShow")
		}
		meta.Title = strings.TrimSpace(meta.Title)
		meta.Description = strings.TrimSpace(meta.Description)
		return meta, bytes.Join(lines[i+1:], []byte("\n")), nil
	}
	return frontmatter{}, nil, errors.New("unclosed YAML frontmatter")
}

type heading struct {
	level int
	title string
}

type segment struct {
	section string
	content string
}

func splitMarkdown(source []byte, strategy string, limit int) []segment {
	root := goldmark.New(goldmark.WithExtensions(extension.GFM)).Parser().Parse(text.NewReader(source))
	var headings []heading
	var blocks []string
	var results []segment
	flush := func() {
		path := make([]string, len(headings))
		for i, title := range headings {
			path[i] = title.title
		}
		for _, part := range pack(blocks, limit) {
			results = append(results, segment{strings.Join(path, " › "), part})
		}
		blocks = nil
	}
	for node := root.FirstChild(); node != nil; node = node.NextSibling() {
		value := plainText(node, source)
		if value == "" {
			continue
		}
		if h, ok := node.(*ast.Heading); ok && strategy == "section" {
			flush()
			for len(headings) > 0 && headings[len(headings)-1].level >= h.Level {
				headings = headings[:len(headings)-1]
			}
			headings = append(headings, heading{h.Level, value})
			continue
		}
		blocks = append(blocks, value)
	}
	if strategy == "document" && len(blocks) > 0 {
		return []segment{{content: strings.Join(blocks, "\n\n")}}
	}
	flush()
	return results
}

func plainText(node ast.Node, source []byte) string {
	var b strings.Builder
	_ = ast.Walk(node, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		switch v := n.(type) {
		case *ast.RawHTML, *ast.HTMLBlock:
			if entering {
				return ast.WalkSkipChildren, nil
			}
		case *ast.FencedCodeBlock, *ast.CodeBlock:
			if entering {
				for i := 0; i < n.Lines().Len(); i++ {
					line := n.Lines().At(i)
					b.Write(line.Value(source))
				}
			}
		case *ast.Text:
			if entering {
				b.Write(v.Segment.Value(source))
				if v.SoftLineBreak() || v.HardLineBreak() {
					b.WriteByte(' ')
				}
			}
		case *ast.String:
			if entering {
				b.Write(v.Value)
			}
		case *ast.AutoLink:
			if entering {
				b.Write(v.Label(source))
			}
		case *extensionast.TableCell:
			if !entering && n.NextSibling() != nil {
				b.WriteString(" | ")
			}
		case *ast.Paragraph, *ast.TextBlock, *extensionast.TableRow, *extensionast.TableHeader:
			if !entering {
				b.WriteByte('\n')
			}
		}
		return ast.WalkContinue, nil
	})
	return strings.TrimSpace(b.String())
}

func pack(blocks []string, limit int) []string {
	var parts []string
	var current []string
	length := 0
	for _, block := range blocks {
		for _, piece := range splitLongBlock(block, limit) {
			size := len([]rune(piece))
			if length > 0 && length+2+size > limit {
				parts = append(parts, strings.Join(current, "\n\n"))
				current, length = nil, 0
			}
			if length > 0 {
				length += 2
			}
			current = append(current, piece)
			length += size
		}
	}
	if len(current) > 0 {
		parts = append(parts, strings.Join(current, "\n\n"))
	}
	return parts
}

func splitLongBlock(value string, limit int) []string {
	runes := []rune(value)
	var parts []string
	for len(runes) > limit {
		cut := 0
		for i := limit - 1; i >= limit/2; i-- {
			isPeriod := runes[i] == '.' && unicode.IsSpace(runes[i+1])
			if strings.ContainsRune("。！？!?\n", runes[i]) || isPeriod {
				cut = i + 1
				break
			}
		}
		if cut == 0 {
			for i := limit - 1; i >= limit/2; i-- {
				if unicode.IsSpace(runes[i]) {
					cut = i + 1
					break
				}
			}
		}
		if cut == 0 {
			cut = limit
		}
		if part := strings.TrimSpace(string(runes[:cut])); part != "" {
			parts = append(parts, part)
		}
		runes = runes[cut:]
	}
	if part := strings.TrimSpace(string(runes)); part != "" {
		parts = append(parts, part)
	}
	return parts
}
