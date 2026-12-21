# Deployment

## Container Image

Built with [ko](https://ko.build/) using a distroless base image (`cgr.dev/chainguard/static:latest`):

```bash
# Build locally
ko build .

# Build via Taskfile
task build-scan-image-ko
```

## Kubernetes Manifests (KCL)

The manifests are generated with KCL from `kcl/`:

| File               | Resource |
|--------------------|----------|
| `schema.k`         | Config schema with defaults and checks |
| `labels.k`         | Command-line options (`config.*`), config instance, common labels |
| `serviceaccount.k` | ServiceAccount |
| `configmap.k`      | ConfigMap with the non-secret settings (`envFrom`), ConfigMap `<name>-rules` |
| `files/rules.yaml` | Default rules (machinery-order-service) |
| `secret.k`         | Secrets (Redis password, Backstage token), only when set |
| `deploy.k`         | Deployment |
| `service.k`, `httproute.k` | None: a catcher serves no HTTP port |
| `main.k`           | Entry point, emits `manifests` |

No Namespace is emitted: the consuming Application creates it
(`CreateNamespace=true`), as for the other homerun2 services.

### Render

```bash
# Dagger KCL module, with tests/kcl-deploy-profile.yaml
task render-manifests-quick

# Another profile or output path
task render-manifests-quick PROFILE=tests/my-cluster.yaml DESTINATION=/tmp/my-cluster.yaml

# kcl CLI, options one by one
kcl run kcl -D config.image=ghcr.io/stuttgart-things/homerun2-backstage-catcher:v0.1.0 -D config.namespace=homerun2
```

### Profile parameters

| Parameter | Default | Description |
|-----------|---------|-------------|
| `config.image` | `ghcr.io/stuttgart-things/homerun2-backstage-catcher:main` | Container image |
| `config.namespace` | `homerun2` | Target namespace |
| `config.replicas` | `1` | Replica count |
| `config.redisAddr` | `redis-stack.homerun2.svc.cluster.local` | `REDIS_ADDR` |
| `config.redisPort` | `6379` | `REDIS_PORT` |
| `config.redisStream` | `messages` | `REDIS_STREAM` |
| `config.redisPassword` | (empty) | `REDIS_PASSWORD`, Secret `<name>-redis` when set |
| `config.consumerGroup` | `homerun2-backstage-catcher` | `CONSUMER_GROUP`; `CONSUMER_NAME` is the pod name |
| `config.backstageUrl` | (empty) | `BACKSTAGE_URL`; empty = log only |
| `config.backstageTokenSecret` | `<name>-backstage` | Secret (key `token`) with `BACKSTAGE_TOKEN`; optional |
| `config.backstageToken` | (empty) | Renders that Secret when set; leave empty and bring the Secret (SOPS, ESO) |
| `config.rules` | `kcl/files/rules.yaml` | Rules file (ConfigMap `<name>-rules`, `RULES_FILE`); a change rolls the pods |
| `config.visibilityTimeout` | `1m` | `VISIBILITY_TIMEOUT` |
| `config.logFormat` | `json` | `LOG_FORMAT` |
| `config.logLevel` | `info` | `LOG_LEVEL` |
| `config.extraEnvVars` | `{}` | Further environment variables (ConfigMap) |
| `config.labels` | `{}` | Extra labels on all resources |

## Kustomize OCI base

Every release renders `kcl/` with `tests/kcl-deploy-profile.yaml`, sets
`config.image` to the released version and pushes the result as a kustomize
base:

```bash
oras pull ghcr.io/stuttgart-things/homerun2-backstage-catcher-kustomize:<version>
kubectl apply -k .
```

By hand: `task push-kustomize-base` (needs `GITHUB_USER` and `GITHUB_TOKEN`).

## Flux App Deployment

The [homerun2 Flux app](https://github.com/stuttgart-things/flux/tree/main/apps/homerun2) deploys Redis Stack and the homerun2 services into a shared namespace with Kustomize Components. To deploy this service with the stack, add a Component for it there.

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
