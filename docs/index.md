# homerun2-backstage-catcher

Order events from homerun2 as Backstage notifications (bell)

## Quick Start

```bash
export REDIS_ADDR=localhost REDIS_PORT=6379 REDIS_STREAM=messages
go run .
```

## Architecture

```
Redis Stream (messages) → homerun2-backstage-catcher → slog output
```
