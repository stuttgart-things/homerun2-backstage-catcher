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
| `BACKSTAGE_URL` | Backstage backend base URL, e.g. `http://backstage.backstage.svc.cluster.local:7007`; empty = log only | (empty) |
| `BACKSTAGE_TOKEN` | Static token of a `backend.auth.externalAccess` entry | (empty) |
| `RULES_FILE` | Rules: who gets a notification for which message | `/etc/homerun2-backstage-catcher/rules.yaml` |
| `VISIBILITY_TIMEOUT` | How long a message whose notification failed stays pending before it is delivered again | `1m` |
| `LOG_FORMAT` | `json` or `text` | `json` |
| `LOG_LEVEL` | `debug`, `info`, `warn`, `error` | `info` |

A new consumer group starts with the messages that arrive after it, not at
the beginning of the stream: a first start does not notify what the stream
still holds. An existing group goes on where it stopped.

## Rules

`RULES_FILE` is a list of rules; the first rule whose filter matches a
message wins, and a message no rule matches is not notified. The KCL module
ships [the rules for machinery-order-service](https://github.com/stuttgart-things/homerun2-backstage-catcher/blob/main/kcl/files/rules.yaml)
(`config.rules` replaces them):

```yaml
rules:
  - name: order-awaiting-approval
    match:                       # field: value, case-insensitive
      system: machinery-order-service
    tags_contain: [awaitingapproval]   # at least one substring in tags
    # tags_exclude: [test]             # none of these substrings
    # severity_min: warning            # homerun2 severity floor
    recipients:                  # entity refs; Backstage expands a group to its members
      - group:default/backstage-platform
    link: /approvals             # relative to Backstage's frontend, or absolute
    severity: high               # critical, high, normal, low; default from the message
    topic: orders                # users can mute a topic in Backstage
  - name: order-events
    match:
      system: machinery-order-service
    recipients: ["{field:assigneename}"]
    link: ["/orders/{tag:order}", "{field:url}"]   # first candidate that resolves
    topic: orders
  # - name: quiet
  #   match: {system: noisy}
  #   drop: true                 # matches and stops: no notification
```

Placeholders: `{field:<name>}` is a message field (`title`, `message`,
`severity`, `author`, `system`, `tags`, `assigneename`, `assigneeaddress`,
`url`, ...), `{tag:<key>}` the value of a `key=value` tag. A candidate with a
placeholder that does not resolve is skipped; a recipient that does not
resolve is left out. `title` and `description` can be set the same way and
default to the message's title and message.

Severity without `severity`: `critical` stays critical, `error` and
`warning` are `high`, `debug` is `low`, everything else `normal`.

## Delivery

- The notification's `scope` is the message's ID: a message delivered
  again replaces its notification instead of adding a second one.
- Backstage unreachable, 408, 425, 429 or 5xx: the message is not
  acknowledged, stays pending and comes back after `VISIBILITY_TIMEOUT`
  (also to another replica, or after a restart).
- Any other answer (401, 403, 400): logged as an error and acknowledged.

## Backstage

The notifications backend accepts only service principals at
`POST /api/notifications/notifications`. Give the catcher a static token:

```yaml
backend:
  auth:
    externalAccess:
      - type: static
        options:
          token: ${HOMERUN2_BACKSTAGE_CATCHER_TOKEN}
          subject: homerun2-backstage-catcher   # the notifications' origin
        accessRestrictions:
          - plugin: notifications
```

On Kubernetes these come from the KCL profile (`config.*`), see
[Deployment](deployment.md).

## Run locally

```bash
# Redis via Dagger in one terminal, the catcher in another
task run-redis-as-service
task run-local
```
