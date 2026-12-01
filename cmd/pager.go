package cmd

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/cli/go-gh/v2/pkg/config"
	"github.com/cli/go-gh/v2/pkg/term"
	"github.com/google/shlex"
)

// preferredPager returns the pager command line, using the same precedence
// as gh: GH_PAGER, then gh's "pager" setting, then PAGER.
func preferredPager() string {
	var configured string
	if cfg, err := config.Read(nil); err == nil {
		// A missing key leaves configured empty.
		configured, _ = cfg.Get([]string{"pager"})
	}

	return firstNonBlank(os.Getenv("GH_PAGER"), configured, os.Getenv("PAGER"))
}

func firstNonBlank(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}

	return ""
}

// pagerArgs splits a pager command line, defaulting to less.
func pagerArgs(command string) ([]string, error) {
	args, err := shlex.Split(command)
	if err != nil {
		return nil, fmt.Errorf("parsing pager command %q: %w", command, err)
	}

	if len(args) == 0 {
		args = []string{"less"}
	}

	// less needs -R to show ANSI colors.
	if name := strings.TrimSuffix(filepath.Base(args[0]), ".exe"); name == "less" {
		args = append(args, "-R")
	}

	return args, nil
}

// page shows text in the user's pager when writing to a terminal.
func page(text string) error {
	if !term.FromEnv().IsTerminalOutput() {
		_, err := fmt.Print(text)
		return err
	}

	return runPager(preferredPager(), text, os.Stdout, os.Stderr)
}

// runPager pipes text through the pager command. It prints the text directly
// only if the pager cannot start, so that nothing is shown twice.
func runPager(command, text string, stdout, stderr io.Writer) error {
	args, err := pagerArgs(command)
	if err == nil {
		c := exec.Command(args[0], args[1:]...)
		c.Stdin = strings.NewReader(text)
		c.Stdout = stdout
		c.Stderr = stderr

		if err = c.Start(); err == nil {
			if err := c.Wait(); err != nil {
				return fmt.Errorf("pager %q: %w", args[0], err)
			}

			return nil
		}
	}

	fmt.Fprintf(stderr, "Warning: could not start pager: %v\n", err)
	_, err = io.WriteString(stdout, text)

	return err
}
