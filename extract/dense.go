package extract

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	denseGoFuncRe         = regexp.MustCompile(`^func\s+(?:\(([^)]*)\)\s+)?([A-Za-z0-9_]+)\s*\(([^)]*)\)\s*(.*)$`)
	denseTSFuncRe         = regexp.MustCompile(`^(?:export\s+)?(?:async\s+)?function\s+([A-Za-z0-9_]+)\s*\(([^)]*)\)\s*(?::\s*([^{]+))?`)
	denseRustVisibilityRe = regexp.MustCompile(`^([ \t]*)pub(?:\([^)]*\))?[ \t]+`)
	denseRustFunctionRe   = regexp.MustCompile(`^([ \t]*(?:(?:async|const|unsafe)[ \t]+|extern(?:[ \t]+"[^"]+")?[ \t]+)*)fn[ \t]+`)
)

// DensifySnippets converts extracted declarations to a compact per-language
// representation. Unknown languages keep their snippets unchanged.
func DensifySnippets(lang string, snippets []string) string {
	out := make([]string, 0, len(snippets))
	for _, snippet := range snippets {
		snippet = strings.TrimSpace(snippet)
		if snippet == "" {
			continue
		}
		switch lang {
		case "go":
			out = append(out, denseGo(snippet))
		case "typescript", "tsx", "javascript", "jsx", "vue", "svelte":
			out = append(out, denseTS(snippet))
		case "rust":
			out = append(out, denseRust(snippet))
		default:
			out = append(out, snippet)
		}
	}
	return strings.Join(out, "\n")
}

// DensifyBody removes indentation and blank lines and folds simple bracket
// joins from an already processed implementation body.
func DensifyBody(content string) string {
	lines := strings.Split(content, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	joined := strings.Join(out, "\n")
	joined = strings.ReplaceAll(joined, "{\n", "{")
	joined = strings.ReplaceAll(joined, "\n}", "}")
	joined = strings.ReplaceAll(joined, ",\n", ",")
	joined = strings.ReplaceAll(joined, "(\n", "(")
	return strings.ReplaceAll(joined, "\n)", ")")
}

func denseGo(s string) string {
	if strings.HasPrefix(s, "func ") {
		m := denseGoFuncRe.FindStringSubmatch(s)
		if m == nil {
			return s
		}
		recv := strings.TrimSpace(m[1])
		name := strings.TrimSpace(m[2])
		args := strings.TrimSpace(m[3])
		ret := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(m[4]), "{}"))
		if ret != "" {
			ret = " " + ret
		}
		if recv != "" {
			fields := strings.Fields(recv)
			if len(fields) > 0 {
				if recvType := strings.TrimPrefix(fields[len(fields)-1], "*"); recvType != "" {
					return fmt.Sprintf("%s.%s(%s)%s", recvType, name, args, ret)
				}
			}
		}
		return fmt.Sprintf("%s(%s)%s", name, args, ret)
	}
	after, ok := strings.CutPrefix(s, "type ")
	if !ok {
		return s
	}
	rest := strings.TrimSpace(after)
	nameEnd := strings.IndexAny(rest, " {")
	if nameEnd == -1 {
		return s
	}
	typeName, body := rest[:nameEnd], strings.TrimSpace(rest[nameEnd+1:])
	if body == "struct {" || strings.HasPrefix(body, "struct {") {
		return fmt.Sprintf("%s{%s}", typeName, strings.Join(denseGoStructFields(body), ","))
	}
	if strings.HasPrefix(body, "interface {") {
		return fmt.Sprintf("%s{%s}", typeName, strings.Join(denseGoInterfaceMethods(body), ";"))
	}
	return s
}

func denseGoStructFields(body string) []string {
	body = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(body), "struct {"), "}"))
	var fields []string
	for line := range strings.SplitSeq(body, "\n") {
		parts := strings.Fields(strings.TrimSpace(line))
		if len(parts) >= 2 {
			fields = append(fields, parts[0]+":"+parts[1])
		}
	}
	return fields
}

func denseGoInterfaceMethods(body string) []string {
	body = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(body), "interface {"), "}"))
	var methods []string
	for line := range strings.SplitSeq(body, "\n") {
		if idx := strings.Index(strings.TrimSpace(line), "("); idx >= 0 {
			methods = append(methods, strings.TrimSpace(line)[:idx]+strings.TrimSpace(line)[idx:])
		}
	}
	return methods
}

func denseTS(s string) string {
	m := denseTSFuncRe.FindStringSubmatch(s)
	if m == nil {
		return s
	}
	args := strings.TrimSpace(m[2])
	ret := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(m[3]), "{}"))
	if ret != "" {
		return fmt.Sprintf("%s(%s):%s", m[1], args, ret)
	}
	return fmt.Sprintf("%s(%s)", m[1], args)
}

func denseRust(s string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		line = denseRustVisibilityRe.ReplaceAllString(line, "$1")
		lines[i] = denseRustFunctionRe.ReplaceAllString(line, "$1")
	}
	return strings.Join(lines, "\n")
}
