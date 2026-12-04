// Package cmd defines the root command and shared
// functionality for the gh-readme CLI tool.
package cmd

import (
	"fmt"
	"slices"
	"strings"

	"github.com/cli/go-gh/v2/pkg/auth"
	"github.com/cli/go-gh/v2/pkg/repository"
	"github.com/givensuman/gh-readme/api"
	"github.com/givensuman/gh-readme/render"
	"github.com/spf13/cobra"
)

// version is set at release time with -ldflags.
var version = "dev"

var ref string

var rootCmd = &cobra.Command{
	Use:     "gh-readme [[host/]owner/repo]",
	Version: version,
	Short:   "Render a GitHub repository's README in the terminal",
	Args:    cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		// Arguments have parsed by now, so later errors don't need usage text.
		cmd.SilenceUsage = true

		repo, err := resolveRepo(args)
		if err != nil {
			return err
		}

		content, err := api.GetReadme(repo.Host, repo.Owner, repo.Name, ref)
		if err != nil {
			return err
		}

		rendered, err := render.Markdown(content)
		if err != nil {
			return fmt.Errorf("rendering README: %w", err)
		}

		return page(rendered)
	},
}

// resolveRepo parses the repository argument, which may be a URL or in
// [HOST/]OWNER/REPO form. Without one, it uses GH_REPO or the git remote of
// the current directory.
func resolveRepo(args []string) (repository.Repository, error) {
	if len(args) == 0 {
		repo, err := repository.Current()
		if err != nil {
			return repository.Repository{}, fmt.Errorf("could not determine repository, pass owner/repo: %w", err)
		}

		return repo, nil
	}

	if err := checkRepoArg(args[0]); err != nil {
		return repository.Repository{}, err
	}

	return repository.Parse(args[0])
}

// checkRepoArg rejects three-part values whose first part isn't a host.
// repository.Parse accepts them, which later fails with a confusing error
// about a missing token.
func checkRepoArg(arg string) error {
	parts := strings.Split(arg, "/")
	// URLs have an empty part or a colon in the first one.
	if len(parts) != 3 {
		return nil
	}

	host := parts[0]
	if strings.ContainsAny(host, ".:") || host == "localhost" || slices.Contains(auth.KnownHosts(), host) {
		return nil
	}

	return fmt.Errorf("invalid repository %q: expected [HOST/]OWNER/REPO (subdirectory READMEs aren't supported)", arg)
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.Flags().StringVar(&ref, "ref", "", "Branch, tag, or commit SHA to fetch README from")
}
