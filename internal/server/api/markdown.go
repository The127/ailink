package api

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

const (
	// mostEscapeRounds is how often asQuote looks for code again after it escaped
	// something. Real texts need two rounds.
	mostEscapeRounds = 4
	// mostInlineSigns limits how long one message can keep the server busy. The time
	// that a parser takes grows with the square of their number.
	mostInlineSigns = 500
)

// Each list has one parser for standard Markdown and one that also knows GitHub's
// additions, because programs follow one or the other. The two disagree about what is
// code, for example in a table.
var (
	inlineParsers = []parser.Parser{
		goldmark.DefaultParser(),
		goldmark.New(goldmark.WithExtensions(extension.GFM)).Parser(),
	}
	// These only know code blocks, and stay fast for every text that isn't nestedDeeply.
	blockParsers = []parser.Parser{
		parser.NewParser(parser.WithBlockParsers(parser.DefaultBlockParsers()...)),
		parser.NewParser(
			parser.WithBlockParsers(parser.DefaultBlockParsers()...),
			parser.WithParagraphTransformers(util.Prioritized(extension.NewTableParagraphTransformer(), 200)),
		),
	}
)

// nestedDeeply are twenty quote or list marks at the start of one line, like in the thread.
var nestedDeeply = regexp.MustCompile(`(?m)^(?:[ \t]*(?:>|(?:[-+*]|\d{1,9}[.)])[ \t])){20}`)

var (
	// GitHub lets a web address swallow the backslash after it, so what starts HTML
	// is never escaped with one.
	markdownSigns = strings.NewReplacer(
		`\`, `\\`, "`", "\\`", `*`, `\*`, `_`, `\_`, `[`, `\[`, `]`, `\]`, `<`, `&lt;`, `>`, `\>`, `#`, `\#`, `|`, `\|`, `~`, `\~`, `&`, `\&`, `$`, `\$`,
	)
	// Editors and other programs also start a new line at the rarer ones.
	lineBreaks = strings.NewReplacer("\r\n", "\n", "\r", "\n", "\v", "\n", "\f", "\n", "\u0085", "\n", "\u2028", "\n", "\u2029", "\n")

	// These would reach out of a quote. HTML can close the quote or hide what comes
	// after it. A definition or a footnote counts for the whole file. An image would
	// tell its server who opens the file, so only the link stays, like in the thread.
	reachesOut = regexp.MustCompile(`<[A-Za-z/!?]|\]:|!\[`)
	startsHTML = regexp.MustCompile(`^<[A-Za-z/!?]`)
	// Some programs take the backtick after an address for a part of it. What is code
	// from there on depends on the program.
	addressUpToCode = regexp.MustCompile("(?:www\\.|://)[^\\s`]*`")
	// An address in angle brackets isn't HTML.
	addressInBrackets = regexp.MustCompile(`^<(?:https?://|mailto:)[^\s<>]*>`)
)

// asPlainMarkdown is a text in one line that Markdown shows as it was written.
func asPlainMarkdown(written string) string {
	return markdownSigns.Replace(withoutControls(strings.Join(strings.Fields(written), " ")))
}

// asQuote is the text as a Markdown quote that nothing in it can leave. Its
// formatting stays, and so does what is code for every program.
func asQuote(written string) string {
	lines := strings.Split(withoutControls(lineBreaks.Replace(written)), "\n")
	for index, line := range lines {
		if line == "" {
			lines[index] = ">"
		} else {
			lines[index] = "> " + line
		}
	}

	quote := strings.Join(lines, "\n")

	// What is escaped can turn code into text, like a code block that began in a
	// comment. So this looks again until there is nothing left to escape.
	for range mostEscapeRounds {
		if !reachesOut.MatchString(quote) {
			return quote
		}

		escaped := escapeOutside(codeIn(quote), quote)
		if escaped == quote {
			return quote
		}

		quote = escaped
	}

	// Only a text made to confuse this gets here. Its code can change.
	return escapeOutside(nil, quote)
}

// withoutControls takes out what could move the cursor in a terminal.
func withoutControls(written string) string {
	return strings.Map(func(character rune) rune {
		if unicode.IsControl(character) && character != '\n' && character != '\t' {
			return unicode.ReplacementChar
		}

		return character
	}, written)
}

// span is a part of a text, from its first byte to the one after its last.
type span struct{ start, stop int }

// codeIn returns what is code for every program that shows Markdown, sorted. If a
// text would take too long, it leaves out the code within lines, or all of it.
func codeIn(markdown string) []span {
	if nestedDeeply.MatchString(markdown) {
		return nil
	}

	blocks := codeInAll(blockParsers, markdown)
	if countOutside(blocks, markdown, "[*_~") > mostInlineSigns {
		return blocks
	}

	code := codeInAll(inlineParsers, markdown)

	for _, found := range addressUpToCode.FindAllStringIndex(markdown, -1) {
		if !isIn(code, found[0]) {
			return blocks
		}
	}

	return code
}

// codeInAll returns what every one of the parsers takes for code.
func codeInAll(parsers []parser.Parser, markdown string) []span {
	inAll := codeSpans(parsers[0], markdown)
	for _, next := range parsers[1:] {
		inAll = overlapOf(inAll, codeSpans(next, markdown))
	}

	return inAll
}

func isIn(code []span, position int) bool {
	_, found := slices.BinarySearchFunc(code, position, func(part span, position int) int {
		switch {
		case part.stop <= position:
			return -1
		case part.start > position:
			return 1
		default:
			return 0
		}
	})

	return found
}

// countOutside counts how many of the signs are not in the code.
func countOutside(code []span, markdown, signs string) int {
	count := 0

	for index, character := range markdown {
		for len(code) > 0 && code[0].stop <= index {
			code = code[1:]
		}

		if (len(code) == 0 || index < code[0].start) && strings.ContainsRune(signs, character) {
			count++
		}
	}

	return count
}

func codeSpans(markdownParser parser.Parser, markdown string) []span {
	var spans []span

	add := func(segment text.Segment) { spans = append(spans, span{start: segment.Start, stop: segment.Stop}) }

	// The function never returns an error, so neither does Walk.
	_ = ast.Walk(markdownParser.Parse(text.NewReader([]byte(markdown))), func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}

		switch node.Kind() {
		case ast.KindCodeBlock, ast.KindFencedCodeBlock:
			for _, line := range node.Lines().Sliced(0, node.Lines().Len()) {
				add(line)
			}
		case ast.KindCodeSpan:
			// It has one text for each line. With more than one, some programs see a
			// new block in the next line instead.
			if written, isText := node.FirstChild().(*ast.Text); isText && node.ChildCount() == 1 {
				add(written.Segment)
			}
		}

		return ast.WalkContinue, nil
	})

	slices.SortFunc(spans, func(first, second span) int { return cmp.Compare(first.start, second.start) })

	return spans
}

func overlapOf(first, second []span) []span {
	var overlap []span

	for len(first) > 0 && len(second) > 0 {
		common := span{start: max(first[0].start, second[0].start), stop: min(first[0].stop, second[0].stop)}
		if common.start < common.stop {
			overlap = append(overlap, common)
		}

		if first[0].stop < second[0].stop {
			first = first[1:]
		} else {
			second = second[1:]
		}
	}

	return overlap
}

// escapeOutside escapes what reaches out of a quote, except in the code.
func escapeOutside(code []span, markdown string) string {
	var escaped strings.Builder

	written := 0
	replaceSign := func(index int, replacement string) {
		start := index
		if isEscaped(markdown, index) {
			// The backslash would show next to the replacement.
			start--
		}

		escaped.WriteString(markdown[written:start] + replacement)
		written = index + 1
	}

	for index := range len(markdown) {
		for len(code) > 0 && code[0].stop <= index {
			code = code[1:]
		}

		if len(code) > 0 && code[0].start <= index {
			continue
		}

		rest := markdown[index:]

		switch {
		case startsHTML.MatchString(rest) && !addressInBrackets.MatchString(rest):
			replaceSign(index, "&lt;")
		case strings.HasPrefix(rest, "!["):
			replaceSign(index, "&#33;")
		case strings.HasPrefix(rest, "]:"):
			escaped.WriteString(markdown[written:index] + `]\`)
			written = index + 1
		}
	}

	return escaped.String() + markdown[written:]
}

// isEscaped reports whether a backslash already takes the meaning from the sign at
// the position. Two backslashes only stand for one.
func isEscaped(markdown string, position int) bool {
	before := markdown[:position]

	return (len(before)-len(strings.TrimRight(before, `\`)))%2 == 1
}
