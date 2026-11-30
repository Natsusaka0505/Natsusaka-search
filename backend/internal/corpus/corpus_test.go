package corpus

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestSectionChunkingPreservesHeadingHierarchy(t *testing.T) {
	input := []byte("## Docker\n\n第一段說明。\n\n### 映像\n\n建立映像。\n\n```sh\n# 保留為程式碼\n" + "```\n\n## 部署\n\n最後一段。")
	chunks := splitMarkdown(input, "section", 150)
	if len(chunks) != 3 {
		t.Fatalf("got %d chunks, want 3: %#v", len(chunks), chunks)
	}
	if chunks[1].section != "Docker › 映像" || !strings.Contains(chunks[1].content, "# 保留為程式碼") {
		t.Fatalf("unexpected image chunk: %#v", chunks[1])
	}
	if chunks[2].section != "部署" {
		t.Fatalf("unexpected final heading: %s", chunks[2].section)
	}
	whole := splitMarkdown(input, "document", 10)
	if len(whole) != 1 || !strings.Contains(whole[0].content, "建立映像。") || whole[0].section != "" {
		t.Fatalf("unexpected whole-document output: %#v", whole)
	}
}

func TestMetadataOnlyWorkAndHiddenPost(t *testing.T) {
	opts := Options{BaseURL: "https://natsusaka.dev", Strategy: "section", MaxChars: 950}
	work := []byte("---\nisShow: true\ntitle: Local Work\ndescription: Demo text\ndate: 2026-04-14\n---\n")
	chunks, err := parse(opts, work, "works", "en", "local-work", "content/work.md")
	if err != nil || len(chunks) != 1 {
		t.Fatalf("unexpected work output: %#v, %v", chunks, err)
	}
	if got := chunks[0]; got.ID != "works/en/local-work/0001" || got.Content != "Demo text" ||
		got.URL != "https://natsusaka.dev/en/works" {
		t.Fatalf("unexpected work chunk: %#v", got)
	}
	hidden, err := parse(opts, []byte("---\nisShow: false\n---\n"), "posts", "zh", "draft", "draft.md")
	if err != nil || len(hidden) != 0 {
		t.Fatalf("hidden file leaked into output: %#v, %v", hidden, err)
	}
}

func TestLargeBlockRespectsUnicodeLimit(t *testing.T) {
	text := "這是一個偏長的中文段落。它有第二句，還有更多文字用來測試。"
	chunks := pack([]string{text}, 12)
	if len(chunks) < 2 || strings.Join(chunks, "") != text {
		t.Fatalf("unexpected chunks: %#v", chunks)
	}
	for _, chunk := range chunks {
		if utf8.RuneCountInString(chunk) > 12 {
			t.Fatalf("chunk exceeded limit: %q", chunk)
		}
	}
}
