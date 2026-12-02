// Package doccomments extracts contiguous comments immediately preceding a source declaration.
package doccomments

import (
	"bytes"
	"slices"
	"strings"
)

// Leading returns contiguous comments directly above start. A declaration must
// be the first non-whitespace content on its line; code and blank lines stop the
// scan. Block comments are recognized only when the caller enables // comments.
func Leading(source []byte, start uint32, lineMarkers ...string) string {
	position := int(start)
	if position <= 0 || position > len(source) {
		return ""
	}

	lineStart := bytes.LastIndex(source[:position], []byte{'\n'}) + 1
	if len(bytes.TrimSpace(source[lineStart:position])) != 0 {
		return ""
	}

	blockComments := slices.Contains(lineMarkers, "//")

	cursor := lineStart
	earliest := lineStart
	found := false
	for cursor > 0 {
		previousEnd := cursor - 1
		previousStart := bytes.LastIndex(source[:previousEnd], []byte{'\n'}) + 1
		line := bytes.TrimSpace(source[previousStart:previousEnd])
		if len(line) == 0 {
			break
		}
		if isLineComment(line, lineMarkers) {
			earliest = previousStart
			cursor = previousStart
			found = true
			continue
		}
		if blockComments {
			if blockStart, ok := leadingBlockCommentStart(source, previousStart, previousEnd); ok {
				earliest = blockStart
				cursor = bytes.LastIndex(source[:blockStart], []byte{'\n'}) + 1
				found = true
				continue
			}
		}
		break
	}

	if !found {
		return ""
	}
	return strings.TrimSpace(string(source[earliest:lineStart]))
}

func leadingBlockCommentStart(source []byte, lineStart, lineEnd int) (int, bool) {
	line := bytes.TrimSpace(source[lineStart:lineEnd])
	if !bytes.HasSuffix(line, []byte("*/")) {
		return 0, false
	}

	closeStart := bytes.LastIndex(source[lineStart:lineEnd], []byte("*/")) + lineStart
	blockStart := bytes.LastIndex(source[:closeStart], []byte("/*"))
	if blockStart < 0 {
		return 0, false
	}
	previousClose := bytes.LastIndex(source[:closeStart], []byte("*/"))
	if previousClose >= 0 {
		blockStart = bytes.LastIndex(source[previousClose+2:closeStart], []byte("/*"))
		if blockStart < 0 {
			return 0, false
		}
		blockStart += previousClose + 2
	}

	blockLineStart := bytes.LastIndex(source[:blockStart], []byte{'\n'}) + 1
	if len(bytes.TrimSpace(source[blockLineStart:blockStart])) != 0 {
		return 0, false
	}
	return blockStart, true
}

func isLineComment(line []byte, markers []string) bool {
	for _, marker := range markers {
		if marker != "" && bytes.HasPrefix(line, []byte(marker)) {
			return true
		}
	}
	return false
}
