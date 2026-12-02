// Package svelte extracts signatures and component tags from Svelte files.
package svelte

// parseSvelte extracts component script declarations and custom component tags.
func parseSvelte(src []byte, exportedOnly bool, comments ...bool) (snippets []string, funcCount int) {
	return parseSingleFileComponent(src, exportedOnly, comments...)
}

// ExtractSignatures extracts declarations and custom component tags.
func ExtractSignatures(src []byte, exportedOnly bool, comments ...bool) (snippets []string, funcCount int, err error) {
	snippets, count := parseSvelte(src, exportedOnly, comments...)
	return snippets, count, nil
}
