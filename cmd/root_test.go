package cmd

import "testing"

func TestCheckRepoArg(t *testing.T) {
	for _, ok := range []string{
		"cli/cli", "github.com/cli/cli", "localhost/o/r", "host:8080/o/r",
		"https://github.com/cli/cli", "git@github.com:cli/cli.git",
	} {
		if err := checkRepoArg(ok); err != nil {
			t.Errorf("checkRepoArg(%q) = %v, want nil", ok, err)
		}
	}

	for _, bad := range []string{"cli/cli/docs", "owner/repo/"} {
		if checkRepoArg(bad) == nil {
			t.Errorf("checkRepoArg(%q) = nil, want error", bad)
		}
	}
}
