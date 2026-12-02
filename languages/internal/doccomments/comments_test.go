package doccomments

import (
	"strings"
	"testing"
)

func TestLeadingRejectsSameLineCodeAndInlineBlockComments(t *testing.T) {
	t.Parallel()

	source := []byte("// docs\nconst value = 1; export function run() {}\n")
	const start = uint32(len("// docs\nconst value = 1; "))
	if got := Leading(source, start, "//"); got != "" {
		t.Fatalf("Leading() leaked same-line code: %q", got)
	}

	source = []byte("const value = 1; /* note */\nfunction run() {}\n")
	const startInlineBlock = uint32(len("const value = 1; /* note */\n"))
	if got := Leading(source, startInlineBlock, "//"); got != "" {
		t.Fatalf("Leading() treated an inline block comment as documentation: %q", got)
	}
}

func TestLeadingUsesOnlyTheRequestedCommentSyntax(t *testing.T) {
	t.Parallel()

	source := []byte("/* not a Python comment */\n# Python docs\ndef run():\n    pass\n")
	const start = uint32(len("/* not a Python comment */\n# Python docs\n"))
	if got, want := Leading(source, start, "#"), "# Python docs"; got != want {
		t.Fatalf("Python Leading() = %q, want %q", got, want)
	}
}

func TestLeadingRecognizesStandaloneBlockComments(t *testing.T) {
	t.Parallel()

	source := []byte("/* first line\n * second line\n */\nfunction run() {}\n")
	const start = uint32(len("/* first line\n * second line\n */\n"))
	got := Leading(source, start, "//")
	if !strings.Contains(got, "first line") || !strings.Contains(got, "second line") {
		t.Fatalf("Leading() omitted a standalone multi-line block comment: %q", got)
	}
}
