package render

import (
	"bytes"
	"slices"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"
	"golang.org/x/net/html"
)

// edit replaces source[start:stop] with text.
type edit struct {
	start, stop int
	text        string
}

// convertHTML rewrites HTML in a Markdown document as Markdown, because
// glamour strips tags: it drops links and images and runs blocks together.
// Code blocks and code spans aren't parsed as HTML, so they're left alone.
func convertHTML(content string) string {
	source := []byte(content)
	parser := goldmark.New(goldmark.WithExtensions(extension.GFM)).Parser()
	doc := parser.Parse(text.NewReader(source))

	var edits []edit
	// The callback never returns an error, so neither does Walk.
	_ = ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}

		switch n := node.(type) {
		case *ast.HTMLBlock:
			if n.Lines().Len() > 0 {
				edits = append(edits, blockEdit(source, n))
			}
		case *ast.RawHTML:
			edits = append(edits, inlineEdits(source, n)...)
		}

		return ast.WalkContinue, nil
	})

	slices.SortFunc(edits, func(a, b edit) int { return a.start - b.start })

	var b strings.Builder
	last := 0
	for _, e := range edits {
		b.Write(source[last:e.start])
		b.WriteString(e.text)
		last = e.stop
	}
	b.Write(source[last:])

	return b.String()
}

// blockEdit converts an HTML block, keeping it inside any enclosing lists
// and quotes.
func blockEdit(source []byte, block *ast.HTMLBlock) edit {
	start := block.Lines().At(0).Start
	stop := block.Lines().At(block.Lines().Len() - 1).Stop
	if block.HasClosure() {
		stop = max(stop, block.ClosureLine.Stop)
	}

	var fragment strings.Builder
	for _, line := range block.Lines().Sliced(0, block.Lines().Len()) {
		fragment.Write(line.Value(source))
	}
	if block.HasClosure() && block.ClosureLine.Start >= block.Lines().At(block.Lines().Len()-1).Stop {
		fragment.Write(block.ClosureLine.Value(source))
	}

	// prefix precedes the block on its first line. Later lines repeat quote
	// markers but indent past list markers, so as not to start new items.
	prefix := string(source[bytes.LastIndexByte(source[:start], '\n')+1 : start])
	continuation := strings.Map(func(r rune) rune {
		if r == '>' || r == '\t' {
			return r
		}

		return ' '
	}, prefix)
	blank := strings.TrimRight(continuation, " \t")

	var b strings.Builder
	// Separate the text from a preceding paragraph. A list item can't start
	// with this blank line.
	if prefix == continuation {
		b.WriteString("\n" + continuation)
	}
	for i, line := range strings.Split(htmlToMarkdown(fragment.String()), "\n") {
		switch {
		case i == 0:
			b.WriteString(line)
		case line == "":
			b.WriteString("\n" + blank)
		default:
			b.WriteString("\n" + continuation + line)
		}
	}
	b.WriteString("\n" + blank + "\n")

	return edit{start, stop, b.String()}
}

// htmlTag is a single parsed tag.
type htmlTag struct {
	kind  html.TokenType
	name  string
	attrs map[string]string
}

// readTag returns the tag of an inline HTML node that fits on one line.
func readTag(source []byte, node ast.Node) (htmlTag, text.Segment, bool) {
	raw, ok := node.(*ast.RawHTML)
	if !ok || raw.Segments.Len() != 1 {
		return htmlTag{}, text.Segment{}, false
	}

	segment := raw.Segments.At(0)
	z := html.NewTokenizer(bytes.NewReader(segment.Value(source)))
	kind := z.Next()
	if kind != html.StartTagToken && kind != html.EndTagToken && kind != html.SelfClosingTagToken {
		return htmlTag{}, segment, false
	}

	token := z.Token()

	return htmlTag{kind, token.Data, attributes(token)}, segment, true
}

func attributes(token html.Token) map[string]string {
	attrs := make(map[string]string, len(token.Attr))
	for _, a := range token.Attr {
		attrs[a.Key] = a.Val
	}

	return attrs
}

// inlineEdits converts images and links written as HTML inside Markdown text.
// Other inline tags are left for glamour to strip.
func inlineEdits(source []byte, node *ast.RawHTML) []edit {
	tag, segment, ok := readTag(source, node)
	if !ok || tag.kind == html.EndTagToken {
		return nil
	}

	switch tag.name {
	case "img":
		return []edit{{segment.Start, segment.Stop, imageMarkdown(tag.attrs["alt"], tag.attrs["src"])}}
	case "a":
		href := tag.attrs["href"]
		if href == "" {
			return nil
		}

		empty := true
		for next := node.NextSibling(); next != nil; next = next.NextSibling() {
			other, end, isTag := readTag(source, next)
			if isTag && other.name == "a" && other.kind == html.EndTagToken {
				if empty {
					return []edit{{segment.Start, segment.Stop, ""}, {end.Start, end.Stop, ""}}
				}

				return []edit{
					{segment.Start, segment.Stop, "["},
					{end.Start, end.Stop, "](" + destination(href) + ")"},
				}
			}

			// Images without alt text are removed, so they aren't content.
			if !isTag || other.name != "img" || other.attrs["alt"] != "" {
				empty = false
			}
		}
	}

	return nil
}

var destinationEscaper = strings.NewReplacer(
	" ", "%20", "\t", "%09", "\n", "%0A", "\r", "%0D", "<", "%3C", ">", "%3E",
)

// destination formats a URL as a Markdown link destination.
func destination(url string) string {
	return "<" + destinationEscaper.Replace(strings.TrimSpace(url)) + ">"
}

var labelEscaper = strings.NewReplacer(`\`, `\\`, "[", `\[`, "]", `\]`)

// imageMarkdown returns the Markdown for an image. Images without alt text
// are treated as decorative and dropped.
func imageMarkdown(alt, src string) string {
	alt = strings.Join(strings.Fields(alt), " ")
	if alt == "" || src == "" {
		return ""
	}

	return "![" + labelEscaper.Replace(alt) + "](" + destination(src) + ")"
}

// blockTags are the HTML elements that start and end a paragraph.
var blockTags = map[string]bool{
	"address": true, "article": true, "blockquote": true, "br": true,
	"center": true, "dd": true, "details": true, "div": true, "dl": true,
	"dt": true, "footer": true, "h1": true, "h2": true, "h3": true,
	"h4": true, "h5": true, "h6": true, "header": true, "hr": true,
	"li": true, "ol": true, "p": true, "section": true, "summary": true,
	"table": true, "tr": true, "ul": true,
}

// htmlConverter accumulates the Markdown for an HTML fragment.
type htmlConverter struct {
	paragraphs []string
	current    strings.Builder
	prefix     string // heading or list marker for the next paragraph

	inLink    bool
	href      string
	linkStart int // offset of the link text in current

	inPre bool
	pre   strings.Builder

	skip string // element whose text is being discarded
}

// flush ends the current paragraph.
func (c *htmlConverter) flush() {
	// A link left open here is never closed, so its text stays plain.
	c.inLink = false
	if words := strings.Fields(c.current.String()); len(words) > 0 {
		c.paragraphs = append(c.paragraphs, c.prefix+strings.Join(words, " "))
		c.prefix = ""
	}
	c.current.Reset()
}

func (c *htmlConverter) closeLink() {
	if !c.inLink {
		return
	}
	c.inLink = false
	if c.href == "" {
		return
	}

	all := c.current.String()
	before, label := all[:c.linkStart], all[c.linkStart:]
	c.current.Reset()
	c.current.WriteString(before)
	if trimmed := strings.TrimSpace(label); trimmed != "" {
		c.current.WriteString("[" + trimmed + "](" + destination(c.href) + ")")
	}
}

// closePre writes the preformatted text as a fenced code block.
func (c *htmlConverter) closePre() {
	if !c.inPre {
		return
	}
	c.inPre = false

	code := strings.Trim(c.pre.String(), "\n")
	c.pre.Reset()
	if code == "" {
		return
	}

	fence := "```"
	for strings.Contains(code, fence) {
		fence += "`"
	}
	c.paragraphs = append(c.paragraphs, fence+"\n"+code+"\n"+fence)
}

func (c *htmlConverter) startTag(name string, attrs map[string]string) {
	switch {
	case name == "script" || name == "style":
		c.skip = name
	case name == "pre":
		c.flush()
		c.inPre = true
	case c.inPre:
		if name == "br" {
			c.pre.WriteString("\n")
		}
	case name == "a":
		c.closeLink()
		c.inLink, c.href, c.linkStart = true, attrs["href"], c.current.Len()
	case name == "img":
		c.current.WriteString(imageMarkdown(attrs["alt"], attrs["src"]))
	case name == "td" || name == "th":
		c.current.WriteString(" ")
	case blockTags[name]:
		// Splitting a link across paragraphs would break it.
		if c.inLink {
			c.current.WriteString(" ")
			return
		}

		c.flush()
		if len(name) == 2 && name[0] == 'h' && name[1] >= '1' && name[1] <= '6' {
			c.prefix = strings.Repeat("#", int(name[1]-'0')) + " "
		} else if name == "li" {
			c.prefix = "- "
		}
	}
}

func (c *htmlConverter) endTag(name string) {
	switch {
	case name == "pre":
		c.closePre()
	case c.inPre:
	case name == "a":
		c.closeLink()
	case blockTags[name]:
		if c.inLink {
			c.current.WriteString(" ")
			return
		}

		c.flush()
		// Drop the marker of an element that turned out to be empty.
		c.prefix = ""
	}
}

// htmlToMarkdown converts an HTML fragment to Markdown, one paragraph per
// block element.
func htmlToMarkdown(fragment string) string {
	var c htmlConverter

	z := html.NewTokenizer(strings.NewReader(fragment))
	for {
		kind := z.Next()
		if kind == html.ErrorToken {
			break
		}

		// Raw keeps entities encoded, so escaped markup stays literal text.
		// It must be read before Token, which modifies the buffer.
		raw := string(z.Raw())
		token := z.Token()

		switch {
		case c.skip != "":
			if kind == html.EndTagToken && token.Data == c.skip {
				c.skip = ""
			}
		case kind == html.TextToken && c.inPre:
			// Code blocks show entities literally, so decode them here.
			c.pre.WriteString(token.Data)
		case kind == html.TextToken:
			if c.inLink {
				raw = labelEscaper.Replace(raw)
			}
			c.current.WriteString(raw)
		case kind == html.StartTagToken || kind == html.SelfClosingTagToken:
			c.startTag(token.Data, attributes(token))
		case kind == html.EndTagToken:
			c.endTag(token.Data)
		}
	}
	c.closePre()
	c.flush()

	return strings.Join(c.paragraphs, "\n\n")
}
