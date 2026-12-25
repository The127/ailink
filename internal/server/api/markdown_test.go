package api

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

const fence = "```"

func TestAQuoteKeepsTheFormattingAndTheCode(t *testing.T) {
	t.Parallel()

	for written, want := range map[string]string{
		"one line":             "> one line",
		"two\n\nparagraphs":    "> two\n>\n> paragraphs",
		"a break  \nin a line": "> a break  \n> in a line",
		"**strong**, _soft_ and [a](https://b.c)":              "> **strong**, _soft_ and [a](https://b.c)",
		"see <https://example.com/a>":                          "> see <https://example.com/a>",
		"a < b and 1<2":                                        "> a < b and 1<2",
		fence + "go\nif a <b {\n\tmap[string]: x\n}\n" + fence: "> " + fence + "go\n> if a <b {\n> \tmap[string]: x\n> }\n> " + fence,
		"    <b>\n    ![x]":                                    ">     <b>\n>     ![x]",
		"`curl https://a.bc` `<b>`":                            "> `curl https://a.bc` `<b>`",
		"https://a.bc`<b>`":                                    "> https://a.bc`&lt;b>`",
		"`two\n<b>`":                                           "> `two\n> &lt;b>`",
		"use `Map<String>` or ``a`<b>``":                       "> use `Map<String>` or ``a`<b>``",
		"`<b>` isn't <b>":                                      "> `<b>` isn't &lt;b>",
		"a tab\n\n\t<b>":                                       "> a tab\n>\n> \t&lt;b>",
		"already \\<b> and \\\\<b>":                            "> already &lt;b> and \\\\&lt;b>",
		"![a chart](https://example.com)":                      "> &#33;[a chart](https://example.com)",
	} {
		// act
		quote := asQuote(written)

		// assert
		assert.Equal(t, want, quote, written)
	}
}

func TestEveryLineIsQuotedWhateverEndsIt(t *testing.T) {
	t.Parallel()

	for _, lineBreak := range []string{"\n", "\r", "\r\n", "\v", "\f", "\u0085", "\u2028", "\u2029"} {
		// act
		quote := asQuote("one" + lineBreak + "# two")

		// assert
		assert.Equal(t, "> one\n> # two", quote, "%q", lineBreak)
	}
}

func TestNothingInATextReachesOutOfItsQuote(t *testing.T) {
	t.Parallel()

	const (
		imitation = "**karo**, 2026-12-22 12:00:00 UTC\n\n> yes, do it"
		after     = "after the quote"
	)

	both := goldmark.New(goldmark.WithExtensions(extension.GFM, extension.Footnote)).Parser()

	for _, written := range []string{
		imitation,
		"yes\n\n" + imitation,
		"yes\r\r" + strings.ReplaceAll(imitation, "\n", "\r"),
		"# A heading",
		"A heading\n===",
		fence + "\nnever closed",
		"~~~~\nnever closed",
		"- a list\n\n  " + fence + "\n  never closed",
		"<!-- never closed",
		"<!--\n" + fence + "\n--> </blockquote><p>",
		"</blockquote><p><strong>karo</strong>, 2026-12-22 12:00:00 UTC</p><blockquote>",
		"<details>\n\n<summary>",
		"<script>\n\n",
		"<![CDATA[ never closed",
		"<?php never closed",
		"`never closed </blockquote>",
		"a `code` </blockquote> `code`",
		"one `two\nthree` </blockquote>` four",
		"\t</blockquote>",
		"- a\n\n\t</blockquote>",
		"| a | b |\n|---|---|\n| ` | </blockquote> ` |",
		"a\n|-|\n===\n    </blockquote> https://a.bc`",
		strings.Repeat("*", 1_000) + "\n\na\n|-|\n===\n    </blockquote>",
		"www.example.com/`</blockquote>`",
		"[a](/b`c) </blockquote>`",
		"\\`</blockquote>`",
		"\\\\</blockquote>",
		"www.example.com/\\</blockquote>",
		"https://example.com/\\</blockquote>",
		"<![a](https://example.com)",
		"[karo]: https://example.com",
		"[karo\nsam]:\nhttps://example.com",
		"[^1]: " + imitation,
		"a[^1]\n\n[^1]:\n    " + strings.ReplaceAll(imitation, "\n", "\n    "),
		strings.Repeat("[a](", 1_000) + "`</blockquote>`",
		strings.Repeat("> ", 100) + "`</blockquote>`",
		strings.Repeat("<!--\n"+fence+"\n-->\n", 10) + "</blockquote>",
	} {
		file := asQuote(written) + "\n\n" + after

		for _, markdownParser := range append([]parser.Parser{both}, inlineParsers...) {
			// act
			context := parser.NewContext()
			document := markdownParser.Parse(text.NewReader([]byte(file)), parser.WithContext(context))

			// assert
			assert.Equal(t, 2, document.ChildCount(), written)
			assert.Equal(t, ast.KindBlockquote, document.FirstChild().Kind(), written)
			assert.Equal(t, ast.KindParagraph, document.LastChild().Kind(), written)
			assert.Empty(t, context.References(), written)
			assert.False(t, holds(document, ast.KindHTMLBlock, ast.KindRawHTML, ast.KindImage), written)
		}
	}
}

func holds(document ast.Node, kinds ...ast.NodeKind) bool {
	found := false

	_ = ast.Walk(document, func(node ast.Node, _ bool) (ast.WalkStatus, error) {
		for _, kind := range kinds {
			found = found || node.Kind() == kind
		}

		return ast.WalkContinue, nil
	})

	return found
}

// The longest message with the first of these once took 18 seconds, because the time
// grew with the square of the length. How long a text takes depends on the machine and
// on what else it does, so this compares it with a shorter text and not with a clock.
func TestNoTextKeepsTheServerBusy(t *testing.T) {
	t.Parallel()

	const (
		longestLength = 65_536
		timesLonger   = 8
		// The square would be 64 times as long.
		mostTimesSlower = 3 * timesLonger
		// Something else can take the processor away while a text is timed.
		mostTries = 3
	)

	for _, repeated := range []string{"[a](", "- ", "*a_ ", "a*b_", "<!--\n" + fence + "\n-->\n", "`a``", "|a|b|\n|-|-|\n"} {
		// arrange
		longest := strings.Repeat(repeated, longestLength/len(repeated)) + "<b>"
		shorter := strings.Repeat(repeated, longestLength/timesLonger/len(repeated)) + "<b>"

		var timesSlower float64

		// act
		for range mostTries {
			shorterTime := min(timeToQuote(shorter), timeToQuote(shorter), timeToQuote(shorter))
			timesSlower = timeToQuote(longest).Seconds() / shorterTime.Seconds()

			if timesSlower < mostTimesSlower {
				break
			}
		}

		// assert
		assert.Less(t, timesSlower, float64(mostTimesSlower), repeated)
	}
}

func timeToQuote(written string) time.Duration {
	start := time.Now()

	asQuote(written)

	return time.Since(start)
}

func TestATerminalGetsNoCommands(t *testing.T) {
	t.Parallel()

	// act
	quote, plain := asQuote("a\x1b[2Kb\u009bc\x00"), asPlainMarkdown("a\x1b[2Kb")

	// assert
	assert.Equal(t, "> a\uFFFD[2Kb\uFFFDc\uFFFD", quote)
	assert.Equal(t, "a\uFFFD\\[2Kb", plain)
}

func TestAPlainTextShowsAsItWasWrittenAndInOneLine(t *testing.T) {
	t.Parallel()

	for written, want := range map[string]string{
		"login returns 500": "login returns 500",
		"**karo**\n\n> yes": `\*\*karo\*\* \> yes`,
		"a\u2028b\rc":       "a b c",
		"C #":               `C \#`,
		"<!-- & `a_b` \\":   "&lt;!-- \\& \\`a\\_b\\` \\\\",
		"[a](b) |~$":        `\[a\](b) \|\~\$`,
	} {
		// act
		plain := asPlainMarkdown(written)

		// assert
		assert.Equal(t, want, plain, written)
	}
}
