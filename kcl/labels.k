"""
Common labels and the config instance for homerun2-backstage-catcher resources
"""

import schema

_truthy = [True, "True", "true"]

# Get command-line options (kcl run -D / -Y, Dagger KCL module parameters)
_image = option("config.image")
_namespace = option("config.namespace")
_replicas = option("config.replicas")
_redisAddr = option("config.redisAddr")
_redisPort = option("config.redisPort")
_redisStream = option("config.redisStream")
_redisPassword = option("config.redisPassword")
_consumerGroup = option("config.consumerGroup")
_backstageUrl = option("config.backstageUrl")
_backstageToken = option("config.backstageToken")
_backstageTokenSecret = option("config.backstageTokenSecret")
_rules = option("config.rules")
_visibilityTimeout = option("config.visibilityTimeout")
_logFormat = option("config.logFormat")
_logLevel = option("config.logLevel")
_extraEnvVars = option("config.extraEnvVars") or {}
_labels = option("config.labels") or {}
_annotations = option("config.annotations") or {}

# Config instance with command-line overrides
config: schema.Homerun2Service = schema.Homerun2Service {
    if _image:
        image = _image
    if _namespace:
        namespace = _namespace
    if _replicas != None:
        replicas = int(_replicas)
    if _redisAddr:
        redisAddr = _redisAddr
    if _redisPort:
        redisPort = _redisPort
    if _redisStream:
        redisStream = _redisStream
    if _redisPassword:
        redisPassword = _redisPassword
    if _consumerGroup:
        consumerGroup = _consumerGroup
    if _backstageUrl:
        backstageUrl = _backstageUrl
    if _backstageToken:
        backstageToken = _backstageToken
    if _backstageTokenSecret:
        backstageTokenSecret = _backstageTokenSecret
    if _rules:
        rules = _rules
    if _visibilityTimeout:
        visibilityTimeout = _visibilityTimeout
    if _logFormat:
        logFormat = _logFormat
    if _logLevel:
        logLevel = _logLevel
    if _extraEnvVars:
        extraEnvVars = _extraEnvVars
    if _labels:
        labels = _labels
    if _annotations:
        annotations = _annotations
}

# Common labels applied to all resources
commonLabels = {
    "app.kubernetes.io/name": config.name
    "app.kubernetes.io/instance": config.name
    "app.kubernetes.io/component": "consumer"
    "app.kubernetes.io/part-of": "homerun2"
    **config.labels
}

# Selector labels for pods
selectorLabels = {
    "app.kubernetes.io/name": config.name
    "app.kubernetes.io/instance": config.name
}
