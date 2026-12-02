package rust

import (
	"bytes"
	"slices"
	"strings"

	sitter "github.com/smacker/go-tree-sitter"
)

func formatRustStruct(node *sitter.Node, src []byte, exportedOnly bool, comments ...bool) string {
	includeComments := len(comments) > 0 && comments[0]
	body := node.ChildByFieldName("body")
	if body == nil || body.Type() != "field_declaration_list" {
		// Tuple and unit structs have different syntax from named-field structs.
		return sanitizeRustSnippet(node.Content(src))
	}

	header := sanitizeRustSnippet(strings.TrimSpace(string(src[node.StartByte():body.StartByte()])))
	var members []string
	for i := range int(body.NamedChildCount()) {
		field := body.NamedChild(i)
		if field.Type() != "field_declaration" {
			continue
		}
		if exportedOnly && !hasRustVisibility(field, src) {
			continue
		}

		member := sanitizeRustSnippet(strings.TrimSpace(field.Content(src)))
		if leading := rustLeadingMetadata(body, i, src, includeComments, "    "); leading != "" {
			member = leading + "\n" + member
		}
		if member != "" {
			members = append(members, member)
		}
	}
	if len(members) == 0 {
		return header + " {}"
	}

	var out strings.Builder
	out.WriteString(header + " {\n")
	for _, member := range members {
		for line := range strings.SplitSeq(member, "\n") {
			if line = strings.TrimSpace(line); line != "" {
				out.WriteString("    " + line + "\n")
			}
		}
	}
	out.WriteString("}")
	return out.String()
}

func rustLeadingMetadata(parent *sitter.Node, index int, src []byte, includeComments bool, indent string) string {
	if index <= 0 {
		return ""
	}

	var lines []string
	nextStart := parent.NamedChild(index).StartByte()
	for previous := index - 1; previous >= 0; previous-- {
		child := parent.NamedChild(previous)
		if hasRustBlankLine(src, child, nextStart) {
			break
		}
		var text string
		switch child.Type() {
		case "attribute_item":
			text = strings.TrimSpace(child.Content(src))
			if isNoisyRustAttribute(text) {
				text = ""
			}
		case "line_comment", "block_comment":
			if includeComments {
				text = strings.TrimSpace(child.Content(src))
			}
		default:
			return joinRustMetadata(lines, indent)
		}
		if text != "" {
			lines = append(lines, text)
		}
		nextStart = child.StartByte()
	}
	return joinRustMetadata(lines, indent)
}

func joinRustMetadata(reverseLines []string, indent string) string {
	if len(reverseLines) == 0 {
		return ""
	}
	var lines []string
	for _, reversedLine := range slices.Backward(reverseLines) {
		for line := range strings.SplitSeq(reversedLine, "\n") {
			if trimmed := strings.TrimSpace(line); trimmed != "" {
				lines = append(lines, indent+trimmed)
			}
		}
	}
	return strings.Join(lines, "\n")
}

func hasRustBlankLine(source []byte, previous *sitter.Node, nextStart uint32) bool {
	newlines := bytes.Count(source[previous.EndByte():nextStart], []byte{'\n'})
	threshold := 1
	if previous.Type() == rustLineComment && previous.EndByte() > previous.StartByte() && source[previous.EndByte()-1] == '\n' {
		threshold = 0
	}
	return newlines > threshold
}

func isNoisyRustAttribute(attribute string) bool {
	compact := strings.Join(strings.Fields(attribute), "")
	return strings.HasPrefix(compact, "#[arg(") || compact == "#[arg]"
}

func sanitizeRustSnippet(source string) string {
	// Rust attributes can alter API shape or availability (for example cfg,
	// repr, cfg_attr, and non_exhaustive), so preserve them verbatim.
	return strings.TrimSpace(source)
}
