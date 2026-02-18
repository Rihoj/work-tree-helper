## Work Tree Helper

Small Go utilities for managing many Git repositories/worktrees at once.

## Commands

### `wtn-multi`

Scans a root directory for repositories, lets you pick repositories with `fzf`,
runs `git wtn` for each selected repository, and writes a VS Code workspace file.

### `wtn-cleanup`

Lists worktrees in the current repository and removes only safe candidates:

- On a branch (not detached)
- `merged-ish` versus a chosen base ref (`git diff --quiet base...branch`)
- Clean working tree (`git status --porcelain` empty)
- Not the currently checked-out worktree

It always prunes stale worktree metadata at the end.

## Requirements

- Go 1.22+
- Git
- `fzf` (for `wtn-multi` selection)
- A configured `git wtn` command/alias in your Git setup
- SSH key at `~/.ssh/id_ed25519` if using `wtn-multi` default SSH flow

## Build

```bash
go build ./cmd/wtn-multi
go build ./cmd/wtn-cleanup
```

## Usage

### `wtn-multi`

```bash
go run ./cmd/wtn-multi \
  --branch feature/my-work \
  --base main \
  --root /path/to/repos
```

Flags:

- `--branch` (required): branch name used for worktrees and workspace naming
- `--base` (default: `main`): base branch passed to `git wtn`
- `--root` (default in code): root path to scan for repositories
- `--output`: path to write `.code-workspace` file
- `--ssh-ttl` (default: `1h`): TTL passed to `ssh-add -t` (empty to skip `-t`)

### `wtn-cleanup`

Interactive (safe by default):

```bash
go run ./cmd/wtn-cleanup --base origin/main
```

Non-interactive (only safe candidates are removed):

```bash
go run ./cmd/wtn-cleanup --base origin/main --yes
```

Flags:

- `--base` (default: `origin/main`): base ref used for merge-equivalence checks
- `--yes`: skip prompt and proceed with removal of safe candidates

## Safety notes (`wtn-cleanup`)

`wtn-cleanup` does **not** auto-remove worktrees that are:

- `DIFF` against base
- `DIRTY` (uncommitted changes)
- `detached`
- `MISSING` (prune handles metadata)
- `current` (the worktree you are running from)

`git fetch --prune` is attempted first; failures are treated as warnings so the
command remains usable when offline.

## Validation

```bash
go test ./...
```

## Release configuration

Semantic-release builds GitHub release assets using `scripts/build-release-assets.sh`.
You can maintain build targets and binaries in `symrelease.env`:

```dotenv
RELEASE_TARGETS="linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64"
RELEASE_BINARIES="wtn-multi=./cmd/wtn-multi wtn-cleanup=./cmd/wtn-cleanup"
RELEASE_ARCHIVE_PREFIX="work-tree-helper"
```
