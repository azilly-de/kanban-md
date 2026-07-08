package tui

import (
	"strings"
	"testing"
)

func TestUnescapeBody_Newlines(t *testing.T) {
	got := unescapeBody(`line1\nline2\nline3`)
	want := "line1\nline2\nline3"
	if got != want {
		t.Errorf("unescapeBody = %q, want %q", got, want)
	}
}

func TestUnescapeBody_Tabs(t *testing.T) {
	got := unescapeBody(`col1\tcol2\tcol3`)
	want := "col1\tcol2\tcol3"
	if got != want {
		t.Errorf("unescapeBody = %q, want %q", got, want)
	}
}

func TestUnescapeBody_Backslash(t *testing.T) {
	got := unescapeBody(`path\\to\\file`)
	want := `path\to\file`
	if got != want {
		t.Errorf("unescapeBody = %q, want %q", got, want)
	}
}

func TestUnescapeBody_CarriageReturn(t *testing.T) {
	got := unescapeBody(`line1\r\nline2`)
	want := "line1\nline2"
	if got != want {
		t.Errorf("unescapeBody = %q, want %q", got, want)
	}
}

func TestUnescapeBody_Empty(t *testing.T) {
	got := unescapeBody("")
	if got != "" {
		t.Errorf("unescapeBody = %q, want empty", got)
	}
}

func TestUnescapeBody_NoEscapes(t *testing.T) {
	got := unescapeBody("plain text without escapes")
	want := "plain text without escapes"
	if got != want {
		t.Errorf("unescapeBody = %q, want %q", got, want)
	}
}

func TestParseTagsCSV_Single(t *testing.T) {
	got := parseTagsCSV("backend")
	if len(got) != 1 || got[0] != "backend" {
		t.Errorf("parseTagsCSV = %v, want [backend]", got)
	}
}

func TestParseTagsCSV_Multiple(t *testing.T) {
	got := parseTagsCSV("backend,api,testing")
	want := []string{"backend", "api", "testing"}
	if len(got) != len(want) {
		t.Fatalf("parseTagsCSV = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("parseTagsCSV[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestParseTagsCSV_Whitespace(t *testing.T) {
	got := parseTagsCSV(" backend , api ,  testing ")
	want := []string{"backend", "api", "testing"}
	if len(got) != len(want) {
		t.Fatalf("parseTagsCSV = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("parseTagsCSV[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestParseTagsCSV_Empty(t *testing.T) {
	got := parseTagsCSV("")
	if len(got) != 0 {
		t.Errorf("parseTagsCSV = %v, want empty", got)
	}
}

func TestParseTagsCSV_OnlyWhitespace(t *testing.T) {
	got := parseTagsCSV(" , , ")
	if len(got) != 0 {
		t.Errorf("parseTagsCSV = %v, want empty", got)
	}
}

func TestRenderMarkdown_FallbackOnError(t *testing.T) {
	// Very wide width to avoid glamour parsing issues.
	got := renderMarkdown("hello", 200)
	if !strings.Contains(got, "hello") {
		t.Errorf("renderMarkdown = %q, should contain 'hello'", got)
	}
}

func TestRenderMarkdown_Empty(t *testing.T) {
	got := renderMarkdown("", 80)
	if got != "" {
		t.Errorf("renderMarkdown = %q, want empty", got)
	}
}

func TestRenderMarkdown_CodeBlock(t *testing.T) {
	body := "```\ncode\n```"
	got := renderMarkdown(body, 80)
	if !strings.Contains(got, "code") {
		t.Errorf("renderMarkdown = %q, should contain 'code'", got)
	}
}

func TestRenderMarkdown_HyphenProtection(t *testing.T) {
	body := "intra-word-hyphens"
	got := renderMarkdown(body, 80)
	if !strings.Contains(got, "-") {
		t.Errorf("renderMarkdown = %q, should contain hyphens", got)
	}
}

func TestRenderMarkdown_Header(t *testing.T) {
	body := "# Title\n\nParagraph text"
	got := renderMarkdown(body, 80)
	if !strings.Contains(got, "Title") {
		t.Errorf("renderMarkdown = %q, should contain 'Title'", got)
	}
	if !strings.Contains(got, "Paragraph") {
		t.Errorf("renderMarkdown = %q, should contain 'Paragraph'", got)
	}
}
