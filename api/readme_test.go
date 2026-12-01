package api

import "testing"

func TestReadmePathEscapesRef(t *testing.T) {
	got := readmePath("o", "r", "a&b#c+d/e")
	want := "repos/o/r/readme?ref=a%26b%23c%2Bd%2Fe"
	if got != want {
		t.Errorf("readmePath() = %q, want %q", got, want)
	}
}
