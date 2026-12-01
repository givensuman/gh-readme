// Package api handles interactions with the GitHub API.
package api

import (
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/cli/go-gh/v2/pkg/api"
)

// readmePath returns the API path of the README for owner/repo at ref.
func readmePath(owner, repo, ref string) string {
	path := fmt.Sprintf("repos/%s/%s/readme", url.PathEscape(owner), url.PathEscape(repo))
	if ref != "" {
		path += "?ref=" + url.QueryEscape(ref)
	}

	return path
}

// GetReadme fetches the README content for owner/repo on host.
// If ref is non-empty the file is fetched at that ref.
func GetReadme(host, owner, repo, ref string) (string, error) {
	client, err := api.NewRESTClient(api.ClientOptions{
		Host: host,
		// The raw media type also works for files over 1 MB, which the
		// default JSON response leaves empty.
		Headers: map[string]string{"Accept": "application/vnd.github.raw+json"},
	})
	if err != nil {
		return "", fmt.Errorf("creating API client: %w", err)
	}

	resp, err := client.Request(http.MethodGet, readmePath(owner, repo, ref), nil)
	if err != nil {
		return "", fmt.Errorf("fetching README for %s/%s: %w", owner, repo, err)
	}
	defer resp.Body.Close()

	content, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("reading README for %s/%s: %w", owner, repo, err)
	}

	return string(content), nil
}
