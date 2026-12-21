"""
Schema definition for homerun2-backstage-catcher deployment configuration
"""

schema Homerun2Service:
    """Configuration for homerun2-backstage-catcher Kubernetes deployment"""

    # Metadata
    name: str = "homerun2-backstage-catcher"
    namespace: str = "homerun2"

    # Image
    # Placeholder for local renders only: the Release workflow replaces it
    # with the released version (kustomize-image-key: config.image), so the
    # published kustomize base pins a real tag.
    image: str = "ghcr.io/stuttgart-things/homerun2-backstage-catcher:main"
    imagePullPolicy: str = "IfNotPresent"

    # Replicas and resources
    replicas: int = 1
    cpuRequest: str = "50m"
    cpuLimit: str = "200m"
    memoryRequest: str = "64Mi"
    memoryLimit: str = "256Mi"

    # Redis (REDIS_ADDR, REDIS_PORT, REDIS_STREAM; REDIS_PASSWORD from the
    # <name>-redis Secret, rendered when redisPassword is set)
    redisAddr: str = "redis-stack.homerun2.svc.cluster.local"
    redisPort: int | str = "6379"
    redisStream: str = "messages"
    redisPassword: str = ""

    # Consumer group (CONSUMER_GROUP). More replicas share the group; each
    # pod is its own consumer (CONSUMER_NAME is the pod name).
    consumerGroup: str = "homerun2-backstage-catcher"

    # Backstage (BACKSTAGE_URL; BACKSTAGE_TOKEN from the Secret
    # backstageTokenSecret, key token). backstageToken renders that Secret;
    # leave it empty and create the Secret yourself (SOPS, ESO) instead.
    # An empty backstageUrl runs the catcher log-only.
    backstageUrl: str = ""
    backstageToken: str = ""
    backstageTokenSecret: str = "{}-backstage".format(name)

    # Rules (RULES_FILE, mounted from the <name>-rules ConfigMap): who gets a
    # notification for which message. Empty = files/rules.yaml, the rules
    # for machinery-order-service.
    rules: str = ""

    # VISIBILITY_TIMEOUT: how long a message whose notification failed stays
    # pending before it is delivered again (Go duration)
    visibilityTimeout: str = "1m"

    # Logging (LOG_FORMAT: json or text, LOG_LEVEL: debug, info, warn, error)
    logFormat: str = "json"
    logLevel: str = "info"

    # Extra environment variables, added to the ConfigMap
    extraEnvVars: {str:str} = {}

    # Labels and annotations
    labels: {str:str} = {}
    annotations: {str:str} = {}

    check:
        name != "", "name must not be empty"
        namespace != "", "namespace must not be empty"
        replicas >= 0, "replicas must be >= 0"
        logFormat in ["json", "text"], "logFormat must be json or text"
        consumerGroup != "", "consumerGroup must not be empty"
