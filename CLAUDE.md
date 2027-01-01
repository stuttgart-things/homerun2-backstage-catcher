# CLAUDE.md

## Project

homerun2-backstage-catcher — Order events from homerun2 as Backstage notifications (bell)

## Tech Stack

- **Language**: Go 1.26+
- **Consumer**: Redis Streams via `redisqueue` (consumer groups)
- **Library**: `homerun-library` for shared types and helpers
- **Build**: ko (`.ko.yaml`), no Dockerfile
- **Deploy**: KCL manifests (`kcl/`), released as a kustomize OCI base
- **CI**: Dagger modules (`.dagger/homerun2-backstage-catcher/main.go`), Taskfile
- **Infra**: GitHub Actions, semantic-release, renovate

## Git Workflow

**Branch-per-issue with PR and merge.**

### Branch naming

- `fix/<issue-number>-<short-description>` for bugs
- `feat/<issue-number>-<short-description>` for features
- `test/<issue-number>-<short-description>` for test-only changes

### Commit messages

- Use conventional commits: `fix:`, `feat:`, `test:`, `chore:`, `docs:`
- End with the `Co-Authored-By:` line of the model that wrote it when Claude authored
- Include `Closes #<issue-number>` to auto-close issues

## Architecture

- `internal/catcher`: Redis Streams consumer (redisqueue). A handler error
  leaves the message pending; it is redelivered after `VISIBILITY_TIMEOUT`.
  New groups start at `$`. `BackstageHandler` returns an error only for
  failures a retry may fix (`backstage.Retryable`).
- `internal/rules`: rules file (first match wins), filters and
  `{field:…}`/`{tag:…}` placeholders as in homerun2-notification-catcher.
- `internal/backstage`: client for `POST /api/notifications/notifications`;
  scope = message ID (no duplicates on redelivery).
- `kcl/files/rules.yaml`: default rules (machinery-order-service), tested by
  `internal/rules` (`TestDefaultRules`).

## Code Conventions

- No Dockerfile — use ko for image builds
- Config via environment variables, loaded once at startup
- Tests: `go test ./...` — unit tests must not require Redis
- KCL (`kcl/`) is the source of truth for the Kubernetes manifests, not hand-written YAML.
  A new env var goes into `internal/config` (or `main.go`), `kcl/schema.k`, `kcl/labels.k`
  and `kcl/configmap.k` (or a Secret in `kcl/secret.k`)
- `tests/kcl-deploy-profile.yaml` is the profile the Release workflow renders and pushes
  (`config.image` is replaced with the released version)
- Lint: `.golangci.yaml` (golangci-lint v2, run by `task lint`); `.pre-commit-config.yaml` for local hooks

## Testing

```bash
go test ./...
task build-test-binary
task lint
task build-scan-image-ko
task render-manifests-quick
```
