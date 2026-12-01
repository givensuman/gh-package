![gh-package logo](./assets/logo.png)

# gh-package

A GitHub CLI extension for managing GitHub Packages.

## Installation

```bash
gh extension install givensuman/gh-package
```

## Authentication

The token from `gh auth login` has no package scopes by default, so commands fail with HTTP 403 until you add them:

```bash
gh auth refresh -h github.com -s read:packages,write:packages,delete:packages
```

| Command | Required scopes |
| --- | --- |
| `list`, `view` | `read:packages` |
| `delete` | `read:packages`, `delete:packages` |
| `restore` | `read:packages`, `write:packages` |

If you authenticate with `GH_TOKEN`, use a personal access token that has these scopes.

## Usage

All commands require `--type` / `-t` with one of: `npm`, `maven`, `rubygems`, `docker`, `nuget`, `container`

Owner context flags (mutually exclusive, both optional):

- `--org <name>` — target an organization's packages
- `--user <username>` — target a specific user's packages
- (neither) — target the authenticated user's packages

### List packages

```bash
gh package list --type npm
gh package list --type container --org myorg
gh package list --type docker --visibility public --limit 10
gh package list --type npm --json
```

List versions of a package:

```bash
gh package list --type npm --versions-of my-package
gh package list --type npm --versions-of my-package --state deleted
```

### View a package

```bash
gh package view my-package --type npm
gh package view my-package --type npm --version 12345
```

### Delete a package

```bash
gh package delete my-package --type npm
gh package delete my-package --type npm --confirm
gh package delete my-package --type npm --version 12345
```

### Restore a deleted package

Package restoration only works within a 30-day window.

```bash
gh package restore my-package --type npm
gh package restore my-package --type npm --version 12345
```

## License

[MIT](./LICENSE)
