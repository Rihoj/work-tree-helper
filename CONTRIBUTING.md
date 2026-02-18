## Contributing

Thanks for contributing.

## Development setup

Requirements:

- Go 1.22+
- Git

Build:

```bash
go build ./cmd/wtn-multi
go build ./cmd/wtn-cleanup
```

## Validation before opening a PR

Run locally:

```bash
gofmt -w .
go vet ./...
go test ./...
```

## Commit and release conventions

This repository uses semantic-release. Commit messages should follow
Conventional Commits, for example:

- `feat: add new cleanup filter`
- `fix: handle detached worktree parsing`
- `docs: clarify release configuration`

## Pull requests

- Keep PRs focused and small when possible.
- Include tests or rationale when behavior changes.
- Update docs for user-visible changes.
- Use the PR template checklist.

## Reporting issues

- Use issue templates for bug reports and feature requests.
- For security issues, see `SECURITY.md`.
