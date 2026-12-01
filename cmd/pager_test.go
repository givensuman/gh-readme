package cmd

import (
	"bytes"
	"runtime"
	"slices"
	"testing"
)

func TestPagerArgs(t *testing.T) {
	for in, want := range map[string][]string{
		"":                      {"less", "-R"},
		"   ":                   {"less", "-R"},
		"/usr/bin/less -F":      {"/usr/bin/less", "-F", "-R"},
		`bat --theme "One Two"`: {"bat", "--theme", "One Two"},
	} {
		got, err := pagerArgs(in)
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("pagerArgs(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
}

func TestRunPager(t *testing.T) {
	var out, errOut bytes.Buffer
	if err := runPager("no-such-pager-binary", "text", &out, &errOut); err != nil || out.String() != "text" {
		t.Errorf("missing pager: out = %q, err = %v", out.String(), err)
	}

	if runtime.GOOS == "windows" {
		return
	}

	out.Reset()
	if err := runPager(`sh -c "cat; exit 1"`, "text", &out, &errOut); err == nil || out.String() != "text" {
		t.Errorf("failing pager: out = %q, err = %v", out.String(), err)
	}
}
