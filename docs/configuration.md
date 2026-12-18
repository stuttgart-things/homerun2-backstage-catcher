# Configuration

homerun2-backstage-catcher is configured with environment variables, read once at startup.

| Variable | Description | Default |
|----------|-------------|---------|
| `REDIS_ADDR` | Redis server address | `localhost` |
| `REDIS_PORT` | Redis server port | `6379` |
| `REDIS_PASSWORD` | Redis password | (empty) |
| `REDIS_STREAM` | Redis stream name | `messages` |
| `CONSUMER_GROUP` | Consumer group name | `homerun2-backstage-catcher` |
| `CONSUMER_NAME` | Consumer name in the group | hostname |
| `LOG_FORMAT` | `json` or `text` | `json` |
| `LOG_LEVEL` | `debug`, `info`, `warn`, `error` | `info` |

On Kubernetes these come from the KCL profile (`config.*`), see
[Deployment](deployment.md).

## Run locally

```bash
# Redis via Dagger in one terminal, the catcher in another
task run-redis-as-service
task run-local
```
