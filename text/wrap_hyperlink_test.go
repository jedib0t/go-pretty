package text

import (
	"regexp"
	"strings"
	"testing"
	"unicode"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var hyperlinkWrappers = []struct {
	name string
	fn   func(string, int) string
}{{"hard", WrapHard}, {"soft", WrapSoft}, {"text", WrapText}}

func TestWrapHyperlinks(t *testing.T) {
	t.Run("basic", func(t *testing.T) {
		for _, terminator := range []string{"\x1b\\", "\a"} {
			for _, url := range []string{"https://a.test/x", "https://example.com/x", "https://a.test/a\\b?q=x;y", "https://a.test/a b/世界"} {
				open := "\x1b]8;id=example;" + url + terminator
				close := "\x1b]8;;" + terminator
				link := func(s string) string { return open + s + close }
				for _, wrap := range hyperlinkWrappers {
					t.Run(wrap.name+"/"+url+"/"+terminator, func(t *testing.T) {
						assert.Equal(t, link("abcd")+"\n"+link("efgh")+"\n"+link("ij"), wrap.fn(link("abcdefghij"), 4))
						spaced := link("abc ") + "\n" + link("def ") + "\n" + link("ghi")
						if wrap.name == "soft" {
							spaced = link("abc") + " \n" + link("def") + " \n" + link("ghi")
						}
						assert.Equal(t, spaced, wrap.fn(link("abc def ghi"), 4))
						assert.Equal(t, link("abcd")+"\n"+"efgh", wrap.fn(link("abcd")+"efgh", 4))
						assert.Equal(t, "abcd\n"+link("efgh"), wrap.fn("abcd"+link("efgh"), 4))
						assert.Equal(t, "\x1b[31m"+link("abcd")+EscapeReset+"\n\x1b[31m"+link("efgh")+EscapeReset,
							wrap.fn("\x1b[31m"+link("abcdefgh")+EscapeReset, 4))
						assert.Equal(t, link("ab\x1b[1mcd")+EscapeReset+"\n\x1b[1m"+link("ef\x1b[22mgh"),
							wrap.fn(link("ab\x1b[1mcdef\x1b[22mgh"), 4))
						assert.Equal(t, link("abcd"), wrap.fn(link("abcd"), 4))
						assert.NotContains(t, wrap.fn(link("abc def ghi"), 4), "\x1b[8m")
					})
				}
			}
		}
	})

	t.Run("boundaries", func(t *testing.T) {
		link := func(s string) string { return Hyperlink("http://a.test", s) }
		for _, wrap := range hyperlinkWrappers {
			t.Run(wrap.name, func(t *testing.T) {
				// a link that fits is returned as it is, with its spaces
				assert.Equal(t, link("a  b"), wrap.fn(link("a  b"), 4))
				// text that just fits in the rest of the line stays on it
				assert.Equal(t, link("abc")+"\n"+link("def"), wrap.fn(link("abcdef"), 3))
				assert.Equal(t, link("ab cd")+"\n"+link("ef"), wrap.fn(link("ab cd ef"), 5))
				// a rune wider than a line is not put after an empty line
				assert.Equal(t, link("生")+"\n"+link("a"), wrap.fn(link("生a"), 1))
			})
		}
	})

	t.Run("adjacent links", func(t *testing.T) {
		left, right := "\x1b]8;;https://left.test/\x1b\\", "\x1b]8;;https://right.test/\x1b\\"
		close := "\x1b]8;;\x1b\\"
		for _, wrap := range hyperlinkWrappers {
			t.Run(wrap.name, func(t *testing.T) {
				input := left + "ab" + close + right + "cdef" + close + "gh"
				expected := left + "ab" + close + right + "cd" + close + "\n" + right + "ef" + close + "gh"
				assert.Equal(t, expected, wrap.fn(input, 4))
			})
		}
	})

	t.Run("grapheme clusters", func(t *testing.T) {
		thumbsUp := "\U0001F44D\U0001F3FD"                     // 4 columns
		family := "\U0001F468\u200D\U0001F469\u200D\U0001F467" // 6 columns
		link := func(s string) string { return Hyperlink("https://example.com/x", s) }
		lines := func(labels ...string) string {
			for idx, label := range labels {
				labels[idx] = link(label)
			}
			return strings.Join(labels, "\n")
		}
		for _, wrap := range hyperlinkWrappers {
			t.Run(wrap.name, func(t *testing.T) {
				// a cluster moves to the next line as a whole
				assert.Equal(t, lines("ab", thumbsUp, "cd"), wrap.fn(link("ab"+thumbsUp+"cd"), 4))
				assert.Equal(t, lines("a", family), wrap.fn(link("a"+family), 6))
				// and so does a link that begins with one
				assert.Equal(t, "ab\n"+lines(thumbsUp, "c"), wrap.fn("ab"+link(thumbsUp+"c"), 4))
				// wider than a whole line: split, to keep to the length
				assert.Equal(t, lines("\U0001F468\u200D", "\U0001F469\u200D", "\U0001F467"), wrap.fn(link(family), 3))
			})
		}
	})

	t.Run("padding and empty label", func(t *testing.T) {
		open, close := "\x1b]8;;https://a.test/\x1b\\", "\x1b]8;;\x1b\\"
		assert.Equal(t, open+"ab"+close+"  \n"+open+"cdef"+close,
			WrapSoft(open+"ab cdef"+close, 4))
		for _, wrap := range hyperlinkWrappers {
			t.Run(wrap.name, func(t *testing.T) {
				assert.Equal(t, open+close+"abcd\nefgh", wrap.fn(open+close+"abcdefgh", 4))
				assert.Equal(t, "abcd\nefgh"+open+close, wrap.fn("abcdefgh"+open+close, 4))
				assert.Equal(t, open+"abcd"+close+"\n"+open+"efgh"+close, wrap.fn(open+"abcdefgh   "+close, 4))
				assert.Equal(t, "abcd\n"+open+close+"efgh", wrap.fn("abcd "+open+close+" efgh", 4))
			})
		}
	})

	t.Run("paragraphs", func(t *testing.T) {
		open, close := "\x1b]8;;https://a.test/\x1b\\", "\x1b]8;;\x1b\\"
		input := open + "abcdef\nghijkl" + close
		assert.Equal(t, open+"abcd"+close+"\n"+open+"ef"+close+"\n"+open+"ghij"+close+"\n"+open+"kl"+close, WrapText(input, 4))
		for _, wrap := range hyperlinkWrappers[:2] { // hard, soft
			t.Run(wrap.name, func(t *testing.T) {
				result := wrap.fn(open+"abcdefgh\n\nijklmnop"+close, 4)
				assert.Equal(t, "abcd\nefgh\n\nijkl\nmnop", StripEscape(result))
				for _, line := range strings.Split(result, "\n") {
					if line != "" {
						assert.True(t, strings.HasSuffix(line, close), "%q", line)
					}
				}
			})
		}
	})

	t.Run("tabs", func(t *testing.T) {
		open, close := "\x1b]8;id=a\tb;https://a.test/path\x1b\\", "\x1b]8;;\x1b\\"
		for _, wrap := range hyperlinkWrappers {
			t.Run(wrap.name, func(t *testing.T) {
				assert.Equal(t, open+"ab    cd"+close, wrap.fn(open+"ab\tcd"+close, 10))
				assert.Contains(t, wrap.fn(open+"abcdefgh"+close, 4), open)
				assert.NotContains(t, wrap.fn(open+"abcdefgh"+close, 4), "id=a    b")
			})
		}
	})

	t.Run("targets", func(t *testing.T) {
		// Read only real OSC 8 and SGR sequences, independently of EscSeqParser.
		sequences := regexp.MustCompile("\x1b(?:\\]8;[^;]*;([^\x1b\a]*)(?:\a|\x1b\\\\)|\\[[0-9;]*m)")
		for _, wrap := range hyperlinkWrappers {
			t.Run(wrap.name, func(t *testing.T) {
				for _, end := range []string{"\a", "\x1b\\"} {
					for _, target := range []string{"https://a.test/a b/世界?q=x;y", "https://a.test/" + strings.Repeat("m", 2100)} {
						open, close := "\x1b]8;id=target;"+target+end, "\x1b]8;;"+end
						for _, label := range []string{"abcdefghij", "ab cdef ghij", "abcd\nefgh\n\nijkl"} {
							for _, width := range []int{1, 2, 3, 4, 5} {
								result := wrap.fn(open+label+close+"!", width)
								active, cursor, visible := "", 0, ""
								consume := func(text string) {
									for _, r := range text {
										if r == '\n' {
											require.Empty(t, active, "link crosses generated line boundary")
										}
										if unicode.IsSpace(r) {
											continue
										}
										if r == '!' {
											require.Empty(t, active, "suffix became linked")
										} else {
											require.Equal(t, target, active)
										}
										visible += string(r)
									}
								}
								for _, indices := range sequences.FindAllStringSubmatchIndex(result, -1) {
									consume(result[cursor:indices[0]])
									if indices[2] >= 0 {
										active = result[indices[2]:indices[3]]
									}
									cursor = indices[1]
								}
								consume(result[cursor:])
								require.Empty(t, active)
								expected := strings.Map(func(r rune) rune {
									if unicode.IsSpace(r) {
										return -1
									}
									return r
								}, label) + "!"
								require.Equal(t, expected, visible)
								require.NotContains(t, result, "\x1b[8m")
							}
						}
					}
				}
			})
		}
	})

	t.Run("unterminated sequences", func(t *testing.T) {
		link := func(s string) string { return Hyperlink("https://example.com/x", s) }
		for _, wrap := range hyperlinkWrappers {
			t.Run(wrap.name, func(t *testing.T) {
				// a link that is never terminated is not a link: the text before it
				// is wrapped, and the sequence is left as it is
				unterminated := "\x1b]8;;https://example.com/x"
				assert.Equal(t, "abcd\nefgh"+unterminated, wrap.fn("abcdefgh"+unterminated, 4))
				assert.Equal(t, link("abcd")+"\n"+link("efgh")+unterminated, wrap.fn(link("abcdefgh")+unterminated, 4))
				// the same goes for any other escape sequence that is never terminated
				assert.Equal(t, link("abcd")+"\n"+link("efgh")+"\x1b[3", wrap.fn(link("abcdefgh")+"\x1b[3", 4))
			})
		}
	})

	t.Run("wide runes", func(t *testing.T) {
		link := func(s string) string { return Hyperlink("https://example.com/x", s) }
		lines := func(labels ...string) string {
			for idx, label := range labels {
				labels[idx] = link(label)
			}
			return strings.Join(labels, "\n")
		}
		for _, wrap := range hyperlinkWrappers {
			t.Run(wrap.name, func(t *testing.T) {
				// a wide rune that does not fit in what is left of the line moves
				// to the next line instead of overflowing this one
				assert.Equal(t, lines("生", "命", "生", "命", "生", "命"), wrap.fn(link("生命生命生命"), 3))
				assert.Equal(t, lines("生命", "生命", "生命"), wrap.fn(link("生命生命生命"), 4))
				assert.Equal(t, lines("a生", "命b"), wrap.fn(link("a生命b"), 3))
				assert.Equal(t, lines("ab", "生", "命c"), wrap.fn(link("ab生命c"), 3))
				// a rune wider than the line gets a line of its own
				assert.Equal(t, lines("生", "命"), wrap.fn(link("生命"), 1))
				// a link that begins with a wide rune that does not fit begins on
				// the next line
				assert.Equal(t, "ab\n"+lines("生", "命"), wrap.fn("ab"+link("生命"), 3))
				assert.Equal(t, "ab"+lines("c", "生"), wrap.fn("ab"+link("c生"), 3))
				// a zero-width rune stays with the rune it combines with
				assert.Equal(t, lines("abc\u0301", "d"), wrap.fn(link("abc\u0301d"), 3))

				for _, line := range strings.Split(wrap.fn(link("生命 a生命b 生命生命"), 5), "\n") {
					assert.LessOrEqual(t, StringWidthWithoutEscSequences(line), 5, "line=%q", line)
				}
			})
		}
	})
}
