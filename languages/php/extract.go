// Package php provides source signature extraction for php files.
package php

import (
	"context"
	"strings"

	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/php"

	"github.com/nexssp/lang/languages/internal/doccomments"
)

func parsePHP(src []byte, exportedOnly bool, comments ...bool) (snippets []string, funcCount int, err error) {
	includeComments := len(comments) > 0 && comments[0]
	p := sitter.NewParser()
	defer p.Close()
	p.SetLanguage(php.GetLanguage())

	tree, err := p.ParseCtx(context.Background(), nil, src)
	if err != nil {
		return nil, 0, err
	}
	defer tree.Close()

	root := tree.RootNode()
	var walk func(*sitter.Node)
	walk = func(node *sitter.Node) {
		for i := range int(node.NamedChildCount()) {
			child := node.NamedChild(i)
			firstSnippet := len(snippets)
			switch child.Type() {
			case "namespace_definition":
				body := child.ChildByFieldName("body")
				if body != nil {
					walk(body)
				}
			case tsFunctionDefinition:
				funcCount++
				body := child.ChildByFieldName("body")
				if body != nil {
					sig := strings.TrimSpace(string(src[child.StartByte():body.StartByte()]))
					snippets = append(snippets, sig+" {}")
				} else {
					snippets = append(snippets, child.Content(src))
				}
			case "class_declaration", "interface_declaration", "trait_declaration", "enum_declaration":
				classSig, count := formatPHPClass(child, src, exportedOnly, includeComments)
				funcCount += count
				snippets = append(snippets, classSig)
			}
			if includeComments && len(snippets) > firstSnippet {
				if leading := doccomments.Leading(src, child.StartByte(), "//", "#"); leading != "" {
					for index := firstSnippet; index < len(snippets); index++ {
						snippets[index] = leading + "\n" + snippets[index]
					}
				}
			}
		}
	}

	walk(root)
	return snippets, funcCount, nil
}

func formatPHPClass(classNode *sitter.Node, src []byte, exportedOnly bool, comments ...bool) (classSignature string, methodCount int) {
	includeComments := len(comments) > 0 && comments[0]
	body := classNode.ChildByFieldName("body")
	if body == nil {
		return classNode.Content(src), 0
	}

	var sb strings.Builder
	sb.WriteString(strings.TrimSpace(string(src[classNode.StartByte():body.StartByte()])) + " {\n")
	count := 0

	for i := range int(body.NamedChildCount()) {
		member := body.NamedChild(i)
		if exportedOnly && member.Type() == "method_declaration" && !isPHPMethodPublic(member, src) {
			continue
		}
		if exportedOnly && (member.Type() == "property_declaration" || member.Type() == "class_const_declaration") && !isPHPMethodPublic(member, src) {
			continue
		}
		switch member.Type() {
		case "method_declaration":
			if includeComments {
				writePHPMemberComments(&sb, src, member.StartByte())
			}
			count++
			mBody := member.ChildByFieldName("body")
			if mBody != nil {
				sb.WriteString("  " + strings.TrimSpace(string(src[member.StartByte():mBody.StartByte()])) + " {}\n")
			} else {
				sb.WriteString("  " + member.Content(src) + "\n")
			}
		case "property_declaration", "class_const_declaration":
			if includeComments {
				writePHPMemberComments(&sb, src, member.StartByte())
			}
			sb.WriteString("  " + member.Content(src) + "\n")
		}
	}
	sb.WriteString("}")
	return sb.String(), count
}

func writePHPMemberComments(sb *strings.Builder, src []byte, start uint32) {
	if leading := doccomments.Leading(src, start, "//", "#"); leading != "" {
		for line := range strings.SplitSeq(leading, "\n") {
			sb.WriteString("  " + strings.TrimSpace(line) + "\n")
		}
	}
}

func isPHPMethodPublic(node *sitter.Node, src []byte) bool {
	for i := range int(node.NamedChildCount()) {
		child := node.NamedChild(i)
		if child.Type() == "visibility_modifier" {
			return strings.TrimSpace(child.Content(src)) == "public"
		}
	}
	return true
}

// ExtractSignatures parses PHP source and emits declaration signatures.
func ExtractSignatures(src []byte, exportedOnly bool, comments ...bool) (snippets []string, funcCount int, err error) {
	return parsePHP(src, exportedOnly, comments...)
}
