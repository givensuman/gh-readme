package render

import (
	"strings"
	"testing"
)

func TestHTMLToMarkdown(t *testing.T) {
	for _, test := range []struct{ name, in, want string }{
		{"link", `<p><a href="https://x.test">Docs</a></p>`, "[Docs](<https://x.test>)"},
		{"link without href", `<a name="top">Top</a>`, "Top"},
		{"unclosed link", `<p><a href="u">Open</p>`, "Open"},
		{"empty link", `<a href="u"><img src="i"></a>`, ""},
		{"link around blocks", `<a href="u"><div>One</div></a>`, "[One](<u>)"},
		{"brackets in link", `<a href="a b">x]</a>`, `[x\]](<a%20b>)`},
		{"image", `<img alt="Logo" src="l.png">`, "![Logo](<l.png>)"},
		{"decorative image", `<img alt="" src="l.png">`, ""},
		{"linked badge", `<a href="ci"><img alt="CI" src="b.svg"></a>`, "[![CI](<b.svg>)](<ci>)"},
		{"headings", "<h1>One</h1><h3>Three</h3>after", "# One\n\n### Three\n\nafter"},
		{"list", "<ul><li><p>a</p></li><li></li><li>b</li></ul>end", "- a\n\n- b\n\nend"},
		{"pre", "<pre><code>\nif a &lt; b {\n    c()\n}\n</code></pre>", "```\nif a < b {\n    c()\n}\n```"},
		{"pre with fence", "<pre>```\nx</pre>", "````\n```\nx\n````"},
		{"entities", "<p>&lt;x&gt;</p>", "&lt;x&gt;"},
		{"script", "<script>alert()</script><p>ok</p>", "ok"},
		{"table", "<table><tr><td>a</td><td>b</td></tr></table>", "a b"},
	} {
		if got := htmlToMarkdown(test.in); got != test.want {
			t.Errorf("%s: htmlToMarkdown(%q) = %q, want %q", test.name, test.in, got, test.want)
		}
	}
}

// rendered returns the words of the plain terminal output for markdown.
func rendered(t *testing.T, markdown string) string {
	t.Helper()
	t.Setenv("GLAMOUR_STYLE", "notty")
	out, err := Markdown(markdown)
	if err != nil {
		t.Fatal(err)
	}

	return strings.Join(strings.Fields(out), " ")
}

func TestMarkdownHTML(t *testing.T) {
	for _, test := range []struct {
		name, in      string
		want, notWant []string
	}{
		{"block", "text\n<h1>Title</h1>\n<p>Tag</p>\n\nbody", []string{"text", "# Title Tag body"}, []string{"<h1>"}},
		{"in list", "- <p>one</p>\n  <p><a href=\"https://x.test\">two</a></p>\n- three", []string{"• one", "two https://x.test", "• three"}, []string{"<p>", "• two"}},
		{"in quote", "> <p>one</p>\n> <p>two</p>\n\nafter", []string{"| one", "| two", "after"}, []string{"<p>", "| after"}},
		{"in quoted list", "> - <div>one</div>\n>   <div>two</div>\n> - three", []string{"| • one", "two", "| • three"}, []string{"<div>"}},
		{"pre", "<pre>\nfirst\n\nsecond\n</pre>", []string{"first second"}, []string{"firstsecond", "```"}},
		{"inline", `see <a href="https://x.test">**docs**</a> and <img alt="Logo" src="https://l.test"> now`, []string{"**docs** https://x.test", "Logo", "https://l.test", "now"}, []string{"<a"}},
		{"inline empty link", `a <a href="https://x.test"><img src="i"></a> b`, []string{"a b"}, []string{"x.test"}},
		{"inline unclosed link", `a <a href="https://x.test">b`, []string{"a b"}, []string{"x.test", "["}},
		{"code", "`<img alt=\"A\" src=\"s\">`\n\n```\n<p><a href=\"u\">c</a></p>\n```", []string{`<img alt="A" src="s">`, `<p><a href="u">c</a></p>`}, nil},
		{"comment", "a\n\n<!-- hidden -->\n\nb", []string{"a b"}, []string{"hidden"}},
		{"escaped markup", "<p>&lt;x&gt;</p>", []string{"<x>"}, nil},
		{"image alt", `<img alt="a [b] <c>" src="https://l.test">`, []string{"a [b] <c>"}, []string{`\`}},
	} {
		got := rendered(t, test.in)
		for _, want := range test.want {
			if !strings.Contains(got, want) {
				t.Errorf("%s: output %q is missing %q", test.name, got, want)
			}
		}
		for _, notWant := range test.notWant {
			if strings.Contains(got, notWant) {
				t.Errorf("%s: output %q contains %q", test.name, got, notWant)
			}
		}
	}
}
