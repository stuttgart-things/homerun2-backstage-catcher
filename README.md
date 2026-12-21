# homerun2-backstage-catcher

Order events from homerun2 as Backstage notifications (bell)

[![Build & Test](https://github.com/stuttgart-things/homerun2-backstage-catcher/actions/workflows/build-test.yaml/badge.svg)](https://github.com/stuttgart-things/homerun2-backstage-catcher/actions/workflows/build-test.yaml)

## How It Works

The catcher connects to a Redis Stream (default: `messages`) via consumer group `homerun2-backstage-catcher` and processes incoming messages.

```
machinery-order-service → omni-pitcher → Redis Stream → homerun2-backstage-catcher → POST /api/notifications/notifications → Backstage bell
```

Rules (YAML, `RULES_FILE`) decide who gets which message: by default orders,
teardowns and changes waiting for approval go to the platform group with a
link to `/approvals`, every other order message to its orderer with a link to
`/orders/<id>`, topic `orders`. A message is acknowledged only once Backstage
took it, so nothing is lost while Backstage is down and a redelivery replaces
its notification instead of doubling it. See
[docs/configuration.md](docs/configuration.md).

## Deployment

<details>
<summary><b>Container image (ko / ghcr.io)</b></summary>

```bash
docker pull ghcr.io/stuttgart-things/homerun2-backstage-catcher:<tag>

docker run \
  -e REDIS_ADDR=redis -e REDIS_PORT=6379 \
  -e REDIS_STREAM=messages \
  ghcr.io/stuttgart-things/homerun2-backstage-catcher:<tag>
```

</details>

<details>
<summary><b>Kubernetes (KCL / kustomize OCI base)</b></summary>

The manifests are generated with KCL from `kcl/`; `tests/kcl-deploy-profile.yaml` is the profile the release renders and pushes as the kustomize base `ghcr.io/stuttgart-things/homerun2-backstage-catcher-kustomize:<version>`.

```bash
task render-manifests-quick
```

See [docs/deployment.md](docs/deployment.md) for the profile parameters.

</details>

## Development

<details>
<summary><b>Configuration reference</b></summary>

| Variable | Description | Default |
|----------|-------------|---------|
| `REDIS_ADDR` | Redis server address | `localhost` |
| `REDIS_PORT` | Redis server port | `6379` |
| `REDIS_PASSWORD` | Redis password | (empty) |
| `REDIS_STREAM` | Redis stream name | `messages` |
| `CONSUMER_GROUP` | Consumer group name | `homerun2-backstage-catcher` |
| `CONSUMER_NAME` | Consumer name | hostname |
| `BACKSTAGE_URL` | Backstage backend URL; empty = log only | (empty) |
| `BACKSTAGE_TOKEN` | Static token (`backend.auth.externalAccess`) | (empty) |
| `RULES_FILE` | Rules file | `/etc/homerun2-backstage-catcher/rules.yaml` |
| `VISIBILITY_TIMEOUT` | Redelivery of a failed message after | `1m` |
| `LOG_FORMAT` | `json` or `text` | `json` |
| `LOG_LEVEL` | `debug`, `info`, `warn`, `error` | `info` |

</details>

## Testing

```bash
# Unit tests (no Redis needed)
go test ./...

# Integration tests (Dagger + Redis)
task build-test-binary

# Lint
task lint

# Build + scan image
task build-scan-image-ko
```

## Links

- [Releases](https://github.com/stuttgart-things/homerun2-backstage-catcher/releases)
- [homerun-library](https://github.com/stuttgart-things/homerun-library)
