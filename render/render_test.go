package render

import (
	"strings"
	"testing"
)

func TestSanitize(t *testing.T) {
	in := "\x1b[1;38;5;39mok\x1b[0m\t\n\x1b]0;title\a\x1b[2J\r\u009b"
	want := "\x1b[1;38;5;39mok\x1b[0m\t\n]0;title[2J"
	if got := sanitize(in); got != want {
		t.Errorf("sanitize() = %q, want %q", got, want)
	}
}

func TestMarkdownRemovesControlSequences(t *testing.T) {
	for _, in := range []string{
		"a \x1b]0;x\a \x1b[2J b",
		"```\n\x1b]0;x\a\x1b[2J\n```",
		"a &#27;]0;x&#7; &#x1b;[2J b",
		"<p>&#27;]0;x&#7;&#27;[2J</p>",
		"<a href=\"https://x/&#27;]0;x&#7;\">l</a>",
		"<img alt=\"&#27;]0;x&#7;&#27;[2J\" src=\"y\">",
		"<pre>&#27;]0;x&#7;&#27;[2J</pre>",
	} {
		out, err := Markdown(in)
		if err != nil {
			t.Fatal(err)
		}
		for _, bad := range []string{"\x1b]", "\x1b[2J", "\a"} {
			if strings.Contains(out, bad) {
				t.Errorf("Markdown(%q) kept %q", in, bad)
			}
		}
	}
}
