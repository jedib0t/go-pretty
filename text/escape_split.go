package text

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// escSeqsMayHoldSpace returns false if every escape sequence in str is a plain
// CSI sequence (like a color), which ends at its first letter and so can never
// have whitespace in it. Text like that can be split at its whitespace with no
// regard for its escape sequences, which is a lot faster than tokenizing it.
// Any other escape sequence (an OSC title or link, a DCS payload, a CSI with
// intermediate bytes like "\x1b[2 q", ...) may have whitespace in it that does
// not separate words.
func escSeqsMayHoldSpace(str string) bool {
	for {
		idx := strings.IndexByte(str, byte(EscapeStartRune))
		if idx < 0 || idx+1 == len(str) {
			return false
		}
		str = str[idx+1:]
		if str[0] != EscapeStartRuneCSI {
			return true
		}
		// skip the parameter bytes; the next byte must be the final one
		end := 1
		for end < len(str) && str[end] >= 0x30 && str[end] <= 0x3f {
			end++
		}
		if end == len(str) {
			return false
		}
		if str[end] < 0x40 || str[end] > 0x7e {
			return true
		}
		str = str[end+1:]
	}
}

// expandTabs replaces every tab in str with four spaces, except for the ones
// inside escape sequences.
func expandTabs(str string) string {
	if !strings.ContainsRune(str, '\t') {
		return str
	}
	if !escSeqsMayHoldSpace(str) {
		return strings.ReplaceAll(str, "\t", "    ")
	}
	var out strings.Builder
	for len(str) > 0 {
		token, rest, escape := escSeqToken(str)
		str = rest
		if !escape && token == "\t" {
			out.WriteString("    ")
		} else {
			out.WriteString(token)
		}
	}
	return out.String()
}

// splitParagraphs splits str at every separator that is not inside an escape
// sequence.
func splitParagraphs(str, separator string) []string {
	if !escSeqsMayHoldSpace(str) {
		return strings.Split(str, separator)
	}
	var paragraphs []string
	var paragraph strings.Builder
	for len(str) > 0 {
		token, rest, escape := escSeqToken(str)
		if !escape && strings.HasPrefix(str, separator) {
			paragraphs = append(paragraphs, paragraph.String())
			paragraph.Reset()
			str = str[len(separator):]
		} else {
			paragraph.WriteString(token)
			str = rest
		}
	}
	return append(paragraphs, paragraph.String())
}

// fieldsWithEscSeqs is strings.Fields for text with escape sequences in it: it
// does not split at whitespace inside an escape sequence.
func fieldsWithEscSeqs(str string) []string {
	if !strings.ContainsRune(str, EscapeStartRune) {
		return strings.Fields(str)
	}
	if !escSeqsMayHoldSpace(str) {
		return mergeEscSeqOnlyFields(strings.Fields(str))
	}
	words, _ := escapeWords(str, unicode.IsSpace)
	return mergeEscSeqOnlyFields(words)
}

// mergeEscSeqOnlyFields attaches fields that contain nothing but escape
// sequences to the field that follows them. Zero-width sequences between two
// separators would otherwise become words of their own, and joining those words
// with spaces adds spaces that were not in the visible text. A trailing
// escape-only field is kept as a field of its own.
func mergeEscSeqOnlyFields(words []string) []string {
	merged := words[:0]
	var pending string
	for _, word := range words {
		if escSeqOnly(word) {
			pending += word
			continue
		}
		merged = append(merged, pending+word)
		pending = ""
	}
	if pending != "" {
		merged = append(merged, pending)
	}
	return merged
}

// escSeqOnly reports whether str consists solely of escape sequences.
func escSeqOnly(str string) bool {
	for len(str) > 0 {
		_, rest, escape := escSeqToken(str)
		if !escape || len(rest) >= len(str) {
			return false
		}
		str = rest
	}
	return true
}

// escapeWords splits text at the runes for which split returns true, except for
// the ones inside escape sequences, and returns the words along with how many
// separators there were. An escape sequence between two separators is a word
// of its own, as it is when splitting with strings.Fields; unlike in
// hyperlinkWords, which attaches it to a word next to it. This keeps the
// output for text without whitespace in its escape sequences as it always was.
func escapeWords(text string, split func(rune) bool) ([]string, int) {
	var words []string
	start, numSpaces := 0, 0
	for idx := 0; idx < len(text); {
		token, _, escape := escSeqToken(text[idx:])
		r, _ := utf8.DecodeRuneInString(token)
		if !escape && split(r) {
			numSpaces++
			if idx > start {
				words = append(words, text[start:idx])
			}
			start = idx + len(token)
		}
		idx += len(token)
	}
	if start < len(text) {
		words = append(words, text[start:])
	}
	return words, numSpaces
}

// escSeqToken returns the first token in str, which must not be empty: a whole
// escape sequence, or else a single rune of text.
func escSeqToken(str string) (token, rest string, escape bool) {
	if str[0] != byte(EscapeStartRune) {
		_, size := utf8.DecodeRuneInString(str)
		return str[:size], str[size:], false
	}
	// The parser also resets its state after its size limit. Find actual OSC 8
	// terminators here so a reset cannot split a URL into visible text.
	if strings.HasPrefix(str, escapeStartConcealOSI) {
		for idx := len(escapeStartConcealOSI); idx < len(str); idx++ {
			if str[idx] == '\a' {
				return str[:idx+1], str[idx+1:], true
			}
			if str[idx] == byte(EscapeStartRune) && idx+1 < len(str) && str[idx+1] == '\\' {
				return str[:idx+2], str[idx+2:], true
			}
		}
		return str, "", true
	}
	parser := EscSeqParser{skipParse: true}
	for idx, r := range str {
		if !parser.ParseRune(r) {
			// the rune is text: the escape sequence was over without it
			return str[:idx], str[idx:], true
		}
		if !parser.InSequence() {
			_, size := utf8.DecodeRuneInString(str[idx:])
			end := idx + size
			return str[:end], str[end:], true
		}
	}
	return str, "", true
}
