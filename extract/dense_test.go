package extract

import (
	"strings"
	"testing"
)

func TestDensifySnippetsPreservesTypeScriptGenericArguments(t *testing.T) {
	const source = "export function index(entries: Map<string, number>, values: Array<Result | Error>): Promise<Record<string, Result>> {}"
	const want = "index(entries: Map<string, number>, values: Array<Result | Error>):Promise<Record<string, Result>>"
	if got := DensifySnippets("typescript", []string{source}); got != want {
		t.Fatalf("dense TypeScript signature = %q, want %q", got, want)
	}
}

func TestDensifySnippetsGoAndRust(t *testing.T) {
	if got := DensifySnippets("go", []string{"type Counter struct { Count int }"}); got != "Counter{Count:int}" {
		t.Fatalf("dense Go struct = %q", got)
	}
	const rust = "pub(crate) fn public_api(value: &str) -> Result<(), Error> {}\npub trait Runner {\n  fn execute(&self, task: Task) -> Result<(), Error>;\n}"
	const want = "public_api(value: &str) -> Result<(), Error> {}\ntrait Runner {\n  execute(&self, task: Task) -> Result<(), Error>;\n}"
	if got := DensifySnippets("rust", []string{rust}); got != want {
		t.Fatalf("dense Rust signature = %q, want %q", got, want)
	}
}

func TestParseDenseSignatureAndBodyContent(t *testing.T) {
	source := "package service\n\n// Public docs\nfunc Public() {\n    println(\"body\")\n}\n"
	signatures, err := Parse("service.go", []byte(source), "go", Options{
		ExportedOnly: true, RemoveBodyFunc: true, StripComments: true, Dense: true,
	})
	if err != nil {
		t.Fatalf("Parse signatures: %v", err)
	}
	if signatures.DenseContent != "Public()" {
		t.Fatalf("dense signatures = %q, want Public()", signatures.DenseContent)
	}
	body, err := Parse("service.go", []byte(source), "go", Options{
		StripComments: true, TrimBlankLines: true, TrimIndent: true, Dense: true,
	})
	if err != nil {
		t.Fatalf("Parse body: %v", err)
	}
	if !strings.Contains(body.DenseContent, `println("body")`) {
		t.Fatalf("dense body = %q; missing implementation", body.DenseContent)
	}
	if strings.Contains(body.DenseContent, "Public docs") {
		t.Fatalf("dense body = %q; comments were not stripped", body.DenseContent)
	}
}
