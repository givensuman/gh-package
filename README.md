![gh-package logo](./assets/logo.png)

# gh-package

## Installation

```bash
gh extension install givensuman/gh-package
```

With Nix, use [nix-gh-extensions](https://github.com/givensuman/nix-gh-extensions).

## Usage

Every command needs `--type` (`-t`), one of `npm`, `maven`, `rubygems`, `docker`, `nuget`, or `container`. Commands act on your own packages unless you pass `--org <name>` or `--user <username>`.

### `list`

```bash
gh package list --type npm
gh package list --type container --org myorg
gh package list --type docker --visibility public --limit 10
gh package list --type npm --json
gh package list --type npm --versions-of my-package
gh package list --type npm --versions-of my-package --state deleted
```

### `view`

```bash
gh package view my-package --type npm
gh package view my-package --type npm --version 12345
gh package view my-package --type npm --json
```

### `delete`

```bash
gh package delete my-package --type npm
gh package delete my-package --type npm --confirm
gh package delete my-package --type npm --version 12345
```

Pressing Enter at the prompt cancels.

### `restore`

Restoring works only within 30 days of deletion.

```bash
gh package restore my-package --type npm
gh package restore my-package --type npm --version 12345
```

### Flags

| Flag | Commands | Description |
| --- | --- | --- |
| `-t`, `--type <type>` | all | Package type (required) |
| `--org <name>` | all | Use an organization's packages. Not with `--user` |
| `--user <username>` | all | Use a user's packages |
| `-J`, `--json` | `list`, `view` | Output JSON |
| `-L`, `--limit <n>` | `list` | Maximum number of results (default 30) |
| `--visibility <value>` | `list` | `public`, `private`, or `internal` |
| `--versions-of <name>` | `list` | List the versions of a package |
| `--state <value>` | `list` | `active` (default) or `deleted`, with `--versions-of` |
| `--version <id>` | `view`, `delete`, `restore` | Act on one version, by its numeric ID |
| `-y`, `--confirm` | `delete` | Skip the confirmation prompt |
| `--version` | `gh package` | Show the version of the extension |

## Requirements

Just requires [GitHub CLI](https://cli.github.com/)! The token from `gh auth login` has no package scopes by default, so commands fail with HTTP 403 until you add them:

```bash
gh auth refresh -h github.com -s read:packages,write:packages,delete:packages
```

| Command | Required scopes |
| --- | --- |
| `list`, `view` | `read:packages` |
| `delete` | `read:packages`, `delete:packages` |
| `restore` | `read:packages`, `write:packages` |

If you sign in with `GH_TOKEN`, use a personal access token that has these scopes.

## License

[MIT](./LICENSE)
