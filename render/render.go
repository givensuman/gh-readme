// Package render turns README Markdown into safe terminal output.
package render

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/charmbracelet/glamour"
)

// Markdown renders content for display in a terminal.
func Markdown(content string) (string, error) {
	rendered, err := glamour.Render(convertHTML(content), "auto")
	if err != nil {
		return "", err
	}

	// Filter the output rather than the input, because rendering decodes
	// entities such as &#27; into real control characters.
	return sanitize(rendered), nil
}

// sgr matches the color and style sequences that glamour emits.
var sgr = regexp.MustCompile(`^\x1b\[[0-9;:]*m`)

// sanitize removes control characters other than newlines, tabs and
// color or style sequences.
func sanitize(s string) string {
	var b strings.Builder
	for i, r := range s {
		if r == '\n' || r == '\t' || !unicode.IsControl(r) || (r == '\x1b' && sgr.MatchString(s[i:])) {
			b.WriteRune(r)
		}
	}

	return b.String()
}
