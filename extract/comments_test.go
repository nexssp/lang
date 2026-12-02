package extract

import (
	"strings"
	"testing"
)

func TestParseRetainsAndStripsDeclarationComments(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		path    string
		lang    string
		source  string
		comment string
	}{
		{
			name:    "Go",
			path:    "sample.go",
			lang:    "go",
			source:  "package sample\n// API documentation.\nfunc PublicAPI() {}\n",
			comment: "API documentation.",
		},
		{
			name:    "Python",
			path:    "sample.py",
			lang:    "python",
			source:  "# API documentation.\ndef public_api():\n    return 1\n",
			comment: "API documentation.",
		},
		{
			name:    "Rust",
			path:    "sample.rs",
			lang:    "rust",
			source:  "/// API documentation.\npub fn public_api() -> i32 { 1 }\n",
			comment: "API documentation.",
		},
		{
			name:    "TypeScript",
			path:    "sample.ts",
			lang:    "typescript",
			source:  "// API documentation.\nexport function publicApi(): number { return 1; }\n",
			comment: "API documentation.",
		},
		{
			name:    "PHP",
			path:    "sample.php",
			lang:    "php",
			source:  "<?php\n/** API documentation. */\nfunction public_api(): int { return 1; }\n",
			comment: "API documentation.",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			api, err := Parse(tc.path, []byte(tc.source), tc.lang, Options{})
			if err != nil {
				t.Fatalf("Parse with comments failed: %v", err)
			}
			apiText := strings.Join(api.Snippets, "\n") + api.Content
			if !strings.Contains(apiText, tc.comment) {
				t.Fatalf("API output omitted declaration comment %q:\n%s", tc.comment, apiText)
			}

			stripped, err := Parse(tc.path, []byte(tc.source), tc.lang, Options{StripComments: true})
			if err != nil {
				t.Fatalf("Parse with comment stripping failed: %v", err)
			}
			strippedText := strings.Join(stripped.Snippets, "\n") + stripped.Content
			if strings.Contains(strippedText, tc.comment) {
				t.Fatalf("stripped output retained declaration comment %q:\n%s", tc.comment, strippedText)
			}
			if len(apiText) <= len(strippedText) {
				t.Fatalf("API output length %d should exceed architecture output length %d", len(apiText), len(strippedText))
			}
		})
	}
}
