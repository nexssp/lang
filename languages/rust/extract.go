package rust

import (
	"context"
	"fmt"
	"strings"

	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/rust"
)

func parseRust(src []byte, exportedOnly bool, comments ...bool) (snippets []string, funcCount int, err error) {
	includeComments := len(comments) > 0 && comments[0]
	p := sitter.NewParser()
	defer p.Close()
	p.SetLanguage(rust.GetLanguage())

	tree, err := p.ParseCtx(context.Background(), nil, src)
	if err != nil {
		return nil, 0, err
	}
	defer tree.Close()

	root := tree.RootNode()
	for i := range int(root.NamedChildCount()) {
		child := root.NamedChild(i)
		firstSnippet := len(snippets)
		if exportedOnly && !isRustItemExported(root, i, child, src) {
			continue
		}

		switch child.Type() {
		case tsFunctionItem:
			funcCount++
			body := child.ChildByFieldName("body")
			if body != nil {
				sig := strings.TrimSpace(string(src[child.StartByte():body.StartByte()]))
				snippets = append(snippets, sanitizeRustSnippet(sig)+" {}")
			} else {
				snippets = append(snippets, sanitizeRustSnippet(child.Content(src)))
			}

		case "struct_item":
			snippets = append(snippets, formatRustStruct(child, src, exportedOnly, includeComments))

		case "enum_item", "union_item", rustTypeItem, rustConstItem, "static_item", "use_declaration", rustForeignModItem, "macro_invocation":
			snippets = append(snippets, sanitizeRustSnippet(child.Content(src)))

		case "trait_item":
			traitSig, count := formatRustTrait(child, src, includeComments)
			funcCount += count
			snippets = append(snippets, traitSig)

		case rustImplItem:
			implSig, count := formatRustImpl(child, src, exportedOnly, includeComments)
			funcCount += count
			if implSig != "" {
				snippets = append(snippets, implSig)
			}

		case tsMacroDefinition:
			snippets = append(snippets, formatRustMacro(child, src))

		case "mod_item":
			modSig, count := formatRustMod(child, src, exportedOnly, includeComments)
			funcCount += count
			if modSig != "" {
				snippets = append(snippets, modSig)
			}
		}

		if len(snippets) > firstSnippet {
			if leading := rustLeadingMetadata(root, i, src, includeComments, ""); leading != "" {
				for index := firstSnippet; index < len(snippets); index++ {
					snippets[index] = leading + "\n" + snippets[index]
				}
			}
		}
	}
	return snippets, funcCount, nil
}

func hasRustVisibility(node *sitter.Node, src []byte) bool {
	for i := range int(node.NamedChildCount()) {
		child := node.NamedChild(i)
		if child.Type() == "visibility_modifier" {
			return strings.TrimSpace(child.Content(src)) == "pub"
		}
	}
	return false
}

func isRustItemExported(parent *sitter.Node, index int, node *sitter.Node, src []byte) bool {
	if hasRustVisibility(node, src) {
		return true
	}
	switch node.Type() {
	case rustImplItem, rustForeignModItem:
		return true
	case tsMacroDefinition:
		return hasRustMacroExportAttribute(parent, index, src)
	default:
		return false
	}
}

func hasRustMacroExportAttribute(parent *sitter.Node, index int, src []byte) bool {
	nextStart := parent.NamedChild(index).StartByte()
	for previous := index - 1; previous >= 0; previous-- {
		child := parent.NamedChild(previous)
		if hasRustBlankLine(src, child, nextStart) {
			return false
		}
		switch child.Type() {
		case "attribute_item":
			attribute := strings.Join(strings.Fields(child.Content(src)), "")
			if attribute == "#[macro_export]" || strings.HasPrefix(attribute, "#[macro_export(") {
				return true
			}
		case rustLineComment, rustBlockComment:
			// Comments may appear between a macro and its outer attributes.
		default:
			return false
		}
		nextStart = child.StartByte()
	}
	return false
}

func isRustTrivia(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	switch node.Type() {
	case rustLineComment, rustBlockComment, "attribute_item":
		return true
	default:
		return false
	}
}

func isRustModuleItem(nodeType string) bool {
	switch nodeType {
	case tsFunctionItem, "struct_item", "enum_item", "union_item", rustTypeItem, rustConstItem, "static_item", "use_declaration", tsMacroDefinition:
		return true
	default:
		return false
	}
}

func formatRustTrait(traitNode *sitter.Node, src []byte, comments ...bool) (traitSignature string, methodCount int) {
	includeComments := len(comments) > 0 && comments[0]
	body := traitNode.ChildByFieldName("body")
	if body == nil {
		return traitNode.Content(src), 0
	}

	var sb strings.Builder
	sb.WriteString(strings.TrimSpace(string(src[traitNode.StartByte():body.StartByte()])) + " {\n")
	count := 0
	for i := range int(body.NamedChildCount()) {
		item := body.NamedChild(i)
		if isRustTrivia(item) {
			continue
		}
		if leading := rustLeadingMetadata(body, i, src, includeComments, "  "); leading != "" {
			sb.WriteString(leading + "\n")
		}
		if item.Type() == tsFunctionItem {
			count++
			fnBody := item.ChildByFieldName("body")
			if fnBody != nil {
				sb.WriteString("  " + strings.TrimSpace(string(src[item.StartByte():fnBody.StartByte()])) + " {}\n")
			} else {
				sb.WriteString("  " + item.Content(src) + "\n")
			}
		} else {
			sb.WriteString("  " + item.Content(src) + "\n")
		}
	}
	sb.WriteString("}")
	return sb.String(), count
}

func formatRustImpl(implNode *sitter.Node, src []byte, exportedOnly bool, comments ...bool) (implSignature string, methodCount int) {
	includeComments := len(comments) > 0 && comments[0]
	body := implNode.ChildByFieldName("body")
	if body == nil {
		return implNode.Content(src), 0
	}

	var sb strings.Builder
	sb.WriteString(strings.TrimSpace(string(src[implNode.StartByte():body.StartByte()])) + " {\n")
	count := 0
	hasMembers := false
	isTraitImpl := implNode.ChildByFieldName("trait") != nil
	for i := range int(body.NamedChildCount()) {
		item := body.NamedChild(i)
		if isRustTrivia(item) {
			continue
		}
		switch item.Type() {
		case tsFunctionItem:
			if exportedOnly && !isTraitImpl && !hasRustVisibility(item, src) {
				continue
			}
			count++
			hasMembers = true
			if leading := rustLeadingMetadata(body, i, src, includeComments, "  "); leading != "" {
				sb.WriteString(leading + "\n")
			}
			fnBody := item.ChildByFieldName("body")
			if fnBody != nil {
				sb.WriteString("  " + strings.TrimSpace(string(src[item.StartByte():fnBody.StartByte()])) + " {}\n")
			} else {
				sb.WriteString("  " + item.Content(src) + "\n")
			}
		case rustTypeItem, rustConstItem, "macro_invocation":
			if exportedOnly && !isTraitImpl && !hasRustVisibility(item, src) {
				continue
			}
			hasMembers = true
			if leading := rustLeadingMetadata(body, i, src, includeComments, "  "); leading != "" {
				sb.WriteString(leading + "\n")
			}
			sb.WriteString("  " + sanitizeRustSnippet(item.Content(src)) + "\n")
		}
	}
	if exportedOnly && !isTraitImpl && !hasMembers {
		return "", 0
	}
	sb.WriteString("}")
	return sb.String(), count
}

func formatRustMacro(node *sitter.Node, src []byte) string {
	name := node.ChildByFieldName("name")
	if name == nil {
		return node.Content(src)
	}
	prefix := strings.TrimSpace(string(src[node.StartByte():name.StartByte()]))
	if prefix == "" {
		prefix = "macro_rules!"
	}
	return fmt.Sprintf("%s %s { /* ... */ }", prefix, name.Content(src))
}

func formatRustMod(modNode *sitter.Node, src []byte, exportedOnly bool, comments ...bool) (moduleSignature string, funcCount int) {
	includeComments := len(comments) > 0 && comments[0]
	body := modNode.ChildByFieldName("body")
	if body == nil {
		return modNode.Content(src), 0
	}

	var sb strings.Builder
	sb.WriteString(strings.TrimSpace(string(src[modNode.StartByte():body.StartByte()])) + " {\n")
	count := 0
	for i := range int(body.NamedChildCount()) {
		child := body.NamedChild(i)
		if exportedOnly && !isRustItemExported(body, i, child, src) {
			continue
		}
		if !isRustModuleItem(child.Type()) {
			continue
		}
		if leading := rustLeadingMetadata(body, i, src, includeComments, "  "); leading != "" {
			sb.WriteString(leading + "\n")
		}
		switch child.Type() {
		case tsFunctionItem:
			count++
			fnBody := child.ChildByFieldName("body")
			if fnBody != nil {
				sb.WriteString("  " + strings.TrimSpace(string(src[child.StartByte():fnBody.StartByte()])) + " {}\n")
			} else {
				sb.WriteString("  " + child.Content(src) + "\n")
			}
		case "struct_item":
			sb.WriteString("  " + formatRustStruct(child, src, exportedOnly, includeComments) + "\n")
		case "enum_item", "union_item", rustTypeItem, rustConstItem, "static_item", "use_declaration":
			sb.WriteString("  " + sanitizeRustSnippet(child.Content(src)) + "\n")
		case tsMacroDefinition:
			sb.WriteString("  " + formatRustMacro(child, src) + "\n")
		}
	}
	sb.WriteString("}")
	return sb.String(), count
}

// ExtractSignatures parses Rust source and emits declaration signatures.
func ExtractSignatures(src []byte, exportedOnly bool, comments ...bool) (snippets []string, funcCount int, err error) {
	return parseRust(src, exportedOnly, comments...)
}
