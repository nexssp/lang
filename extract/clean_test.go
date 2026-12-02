package extract

import (
	"bytes"
	"strings"
	"testing"
)

func TestCleanSource_ParityAndEdgeCases(t *testing.T) {
	t.Parallel()

	t.Run("Comments in string literals must not be stripped", func(t *testing.T) {
		t.Parallel()

		code := []byte(`const url = "http://example.com/api"; // comment`)
		var buf bytes.Buffer
		CleanSource(code, Options{StripComments: true}, &buf)

		out := buf.String()
		if !strings.Contains(out, `"http://example.com/api"`) {
			t.Fatalf("URL inside string was corrupted: %s", out)
		}
		if strings.Contains(out, "// comment") {
			t.Fatalf("comment was not stripped: %s", out)
		}
	})

	t.Run("Trim indent and blank line collapsing", func(t *testing.T) {
		t.Parallel()

		code := []byte("line1\n\t   line2\n\n\n\n\nline3\n")
		var buf bytes.Buffer
		CleanSource(code, Options{TrimIndent: true, TrimBlankLines: true}, &buf)

		expected := "line1\nline2\n\nline3\n"
		if buf.String() != expected {
			t.Fatalf("unexpected formatting:\ngot:\n%q\nwant:\n%q", buf.String(), expected)
		}
	})

	t.Run("Python comments respect strings and operators", func(t *testing.T) {
		t.Parallel()

		code := []byte("# module comment\nvalue = '# inside string'  # trailing comment\nurl = 'https://example.com'\ntext = '''# inside triple string\nstill text # not a comment'''\nquotient = left // right # trailing floor-division comment\n")
		var buf bytes.Buffer
		CleanSource(code, Options{StripComments: true, Language: "python"}, &buf)

		want := "value = '# inside string'  \nurl = 'https://example.com'\ntext = '''# inside triple string\nstill text # not a comment'''\nquotient = left // right \n"
		if got := buf.String(); got != want {
			t.Fatalf("Python comment stripping mismatch:\ngot:\n%q\nwant:\n%q", got, want)
		}
	})
}

func TestParseInfersLanguageForFallbackContent(t *testing.T) {
	t.Parallel()

	source := []byte(`text = '''# inside string
still text # not a comment'''
quotient = left // right # trailing comment
# standalone comment
`)
	result, err := Parse("script.py", source, "python", Options{StripComments: true})
	if err != nil {
		t.Fatalf("Parse() returned an error: %v", err)
	}

	want := "text = '''# inside string\nstill text # not a comment'''\nquotient = left // right \n"
	if result.Content != want {
		t.Fatalf("Python fallback cleanup mismatch:\ngot:\n%q\nwant:\n%q", result.Content, want)
	}
}
