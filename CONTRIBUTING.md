# Contributing

## Branch workflow

`main` is protected: **open a pull request** for changes instead of pushing directly.

1. Branch from latest `main`: `git checkout -b feat/your-change`
2. Commit with [Conventional Commits](https://www.conventionalcommits.org/) (`feat:`, `fix:`, `docs:`, …)
3. Push and open a PR: `gh pr create`
4. Wait for CI (Go CI, Super-Linter, CodeQL) to pass
5. Request review and merge via the GitHub UI

## Local checks

```bash
go vet ./...
go test ./...
go build ./...
./showcase/capture.sh   # optional, when changing UI
```

## Showcase updates

When the dashboard layout or styling changes, regenerate assets:

```bash
./showcase/capture.sh
git add showcase/
```
