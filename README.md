![gh-readme logo](./assets/logo.png)

# gh-readme

A GitHub CLI extension for viewing READMEs.

## Install

```bash
gh extension install givensuman/gh-readme
```

## Usage

```
gh readme [[host/]owner/repo] [--ref <branch|tag|sha>]
```

The repository can also be a URL. Without it, `gh readme` uses `GH_REPO` or the
git remote of the current directory.

### Examples

```bash
gh readme
gh readme cli/cli
gh readme https://github.com/cli/cli
gh readme cli/cli --ref v1.0.0
```

👇🏼

![gh-readme screenshot](./assets/screenshot.png)

## Flags

| Flag    | Description                                     |
| ------- | ----------------------------------------------- |
| `--ref` | Branch, tag, or commit SHA to fetch README from |

## Pager

In a terminal, output goes through the first of these that is set: `GH_PAGER`,
the `pager` setting in `gh config`, or `PAGER`. The default is `less`. Piped
output is printed directly.

## License

[MIT](./LICENSE)
