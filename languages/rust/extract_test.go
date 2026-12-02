package rust

import (
	"strings"
	"testing"
)

func TestParseRustSnippets(t *testing.T) {
	rustCode := []byte(`
pub struct ServiceConfig {
    pub host: String,
    port: u16,
}

pub trait Runner {
    fn execute(&self);
}

impl Runner for ServiceConfig {
    pub fn start(&self) {
        println!("Starting...");
    }

    fn internal_step(&self) {}
}

pub fn public_boot() -> bool {
    true
}

fn internal_boot() {}
`)

	t.Run("Rust Public AST Signatures", func(t *testing.T) {
		snippets, funcCount, err := parseRust(rustCode, true)
		if err != nil {
			t.Fatalf("parseRust failed: %v", err)
		}

		joined := strings.Join(snippets, "\n")

		if !strings.Contains(joined, "pub struct ServiceConfig") {
			t.Errorf("expected pub struct ServiceConfig")
		}
		if !strings.Contains(joined, "pub trait Runner") {
			t.Errorf("expected pub trait Runner")
		}
		if !strings.Contains(joined, "pub fn public_boot() -> bool {}") {
			t.Errorf("expected public_boot signature, got:\n%s", joined)
		}
		if strings.Contains(joined, "fn internal_boot()") {
			t.Errorf("did not expect private function internal_boot")
		}
		if funcCount < 2 {
			t.Errorf("expected at least 2 public functions, got %d", funcCount)
		}
	})
}

func TestParseRustExtendedFeatures(t *testing.T) {
	rustCode := []byte(`
pub mod network {
    pub fn connect() -> bool {
        true
    }
}

pub use network::connect;

#[macro_export]
macro_rules! define_handler {
    ($name:ident) => {
        pub fn $name() {}
    };
}

pub trait Service {
    type Context;
    const TIMEOUT: u32 = 5000;

    fn ping(&self);

    fn default_health_check(&self) -> bool {
        true
    }
}

impl Service for network::connect {
    type Context = String;
    const TIMEOUT: u32 = 1000;

    fn ping(&self) {
        println!("pong");
    }
}
`)

	snippets, funcCount, err := parseRust(rustCode, true)
	if err != nil {
		t.Fatalf("parseRust failed: %v", err)
	}

	joined := strings.Join(snippets, "\n")

	if !strings.Contains(joined, "macro_rules! define_handler { /* ... */ }") {
		t.Errorf("expected stripped macro signature, got:\n%s", joined)
	}
	if !strings.Contains(joined, "fn default_health_check(&self) -> bool {}") {
		t.Errorf("expected stripped default trait method, got:\n%s", joined)
	}
	if !strings.Contains(joined, "type Context = String;") || !strings.Contains(joined, "const TIMEOUT: u32 = 1000;") {
		t.Errorf("expected associated items in impl block, got:\n%s", joined)
	}
	if !strings.Contains(joined, "pub mod network") || !strings.Contains(joined, "pub use network::connect;") {
		t.Errorf("expected module and re-export declarations, got:\n%s", joined)
	}
	if funcCount < 3 {
		t.Errorf("expected at least 3 functions counted, got %d", funcCount)
	}
}

func TestExportedRustStructNormalizesFieldsAndDropsNoisyAttributes(t *testing.T) {
	source := []byte(`#[derive(Clone, Debug)]
pub struct Opts {
    #[arg(
        long,
        short = 'H',
        help = "Search hidden files"
    )]
    pub visible: bool,
    hidden: String,
    pub(crate) internal: bool,
}
`)
	snippets, _, err := parseRust(source, true)
	if err != nil {
		t.Fatalf("parseRust failed: %v", err)
	}
	joined := strings.Join(snippets, "\n")
	if !strings.Contains(joined, "pub struct Opts {\n    pub visible: bool\n}") {
		t.Errorf("normalized public struct missing or misindented:\n%s", joined)
	}
	for _, unwanted := range []string{"#[arg", "hidden:", "internal:"} {
		if strings.Contains(joined, unwanted) {
			t.Errorf("private member or noisy attribute %q remained:\n%s", unwanted, joined)
		}
	}
}

func TestExportedOnlyFiltersRustVisibilityAndAttributes(t *testing.T) {
	source := []byte(`#[derive(Clone, Debug)]
pub struct PublicOptions {
    #[arg(long, help = "visible option")]
    pub visible: bool,
    hidden: String,
    pub(crate) internal: bool,
}

pub(crate) fn crate_only() {}
pub fn public_api() {}

macro_rules! private_macro { () => {} }
#[macro_export]
macro_rules! exported_macro { () => {} }

pub mod nested {
    macro_rules! private_nested_macro { () => {} }
    #[macro_export]
    macro_rules! exported_nested_macro { () => {} }
}
`)

	snippets, _, err := parseRust(source, true)
	if err != nil {
		t.Fatalf("parseRust failed: %v", err)
	}
	joined := strings.Join(snippets, "\n")
	if !strings.Contains(joined, "pub visible: bool") {
		t.Fatalf("expected public field to remain:\n%s", joined)
	}
	if strings.Contains(joined, "#[arg") || strings.Contains(joined, "hidden:") || strings.Contains(joined, "internal:") || strings.Contains(joined, "crate_only") {
		t.Fatalf("private fields/items or noisy attributes leaked:\n%s", joined)
	}
	if !strings.Contains(joined, "pub fn public_api() {}") {
		t.Fatalf("expected unrestricted public function:\n%s", joined)
	}
	for _, want := range []string{"exported_macro", "exported_nested_macro"} {
		if !strings.Contains(joined, want) {
			t.Errorf("exported macro %q missing:\n%s", want, joined)
		}
	}
	for _, unwanted := range []string{"private_macro", "private_nested_macro"} {
		if strings.Contains(joined, unwanted) {
			t.Errorf("unexported macro %q leaked:\n%s", unwanted, joined)
		}
	}
}

func TestRustAttributesTupleStructsAndComments(t *testing.T) {
	source := []byte(`/// Tuple documentation.
#[cfg(feature = "native")]
#[repr(C)]
#[non_exhaustive]
pub struct Tuple(pub i32, i32);

#[allow(unused_macros)]
#[macro_export]
macro_rules! exported_macro { () => {} }

pub trait Api {
    /// Method documentation.
    fn call(&self);
}

pub mod nested {
    // Nested function docs.
    pub fn run() {}
}
`)
	snippets, _, err := parseRust(source, true, true)
	if err != nil {
		t.Fatalf("parseRust failed: %v", err)
	}
	joined := strings.Join(snippets, "\n")
	for _, want := range []string{
		"#[cfg(feature = \"native\")]",
		"#[repr(C)]",
		"#[non_exhaustive]",
		"pub struct Tuple(pub i32, i32);",
		"#[macro_export]",
		"exported_macro",
		"Method documentation.",
		"Nested function docs.",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("expected %q in Rust output:\n%s", want, joined)
		}
	}
	if strings.Contains(joined, "pub struct Tuple {") {
		t.Fatalf("tuple struct was rewritten with invalid named-field syntax:\n%s", joined)
	}

	commentSource := []byte("pub trait Comments {\n    // one\n    // two\n    fn run(&self);\n}\n")
	comments, _, err := parseRust(commentSource, false, true)
	if err != nil {
		t.Fatalf("parseRust comments failed: %v", err)
	}
	commentText := strings.Join(comments, "\n")
	if strings.Count(commentText, "// one") != 1 || strings.Count(commentText, "// two") != 1 {
		t.Fatalf("trait comments were duplicated:\n%s", commentText)
	}
}
