![gh-readme logo](./assets/logo.png)

# gh-readme

## Installation

```bash
gh extension install givensuman/gh-readme
```

With Nix, use [nix-gh-extensions](https://github.com/givensuman/nix-gh-extensions).

## Usage

```bash
gh readme [[host/]owner/repo] [--ref <branch|tag|sha>]
```

The repository can also be a URL. Without it, `gh readme` uses `GH_REPO` or the git remote of the current directory.

```bash
gh readme
gh readme cli/cli
gh readme https://github.com/cli/cli
gh readme cli/cli --ref v1.0.0
```

![gh-readme screenshot](./assets/screenshot.png)

| Flag | Description |
| --- | --- |
| `--ref` | Branch, tag, or commit SHA to read the README from |
| `--version` | Show the version |

## Configuration

In a terminal, output goes through the first pager that is set: `GH_PAGER`, the `pager` setting in `gh config`, or `PAGER`. The default is `less`. Piped output is printed directly.

## Requirements

Just requires [GitHub CLI](https://cli.github.com/)! Sign in with `gh auth login`.

## License

[MIT](./LICENSE)
