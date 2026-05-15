![gh-package logo](./assets/logo.png)

# gh-package

A GitHub CLI extension for managing GitHub Packages.

## Installation

```bash
gh extension install givensuman/gh-package
```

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
