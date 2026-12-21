"""
ConfigMap for homerun2-backstage-catcher: the non-secret settings (envFrom)
"""

import file
import labels

config = labels.config

configMap = {
    apiVersion: "v1"
    kind: "ConfigMap"
    metadata: {
        name: "{}-config".format(config.name)
        namespace: config.namespace
        labels: labels.commonLabels
    }
    data: {
        LOG_FORMAT: config.logFormat
        LOG_LEVEL: config.logLevel
        REDIS_ADDR: config.redisAddr
        REDIS_PORT: str(config.redisPort)
        REDIS_STREAM: config.redisStream
        CONSUMER_GROUP: config.consumerGroup
        BACKSTAGE_URL: config.backstageUrl
        RULES_FILE: "/etc/{}/rules.yaml".format(config.name)
        VISIBILITY_TIMEOUT: config.visibilityTimeout
        **config.extraEnvVars
    }
}

# The rules (RULES_FILE): config.rules, else the default for
# machinery-order-service.
rulesConfigMap = {
    apiVersion: "v1"
    kind: "ConfigMap"
    metadata: {
        name: "{}-rules".format(config.name)
        namespace: config.namespace
        labels: labels.commonLabels
    }
    data: {
        "rules.yaml": config.rules or file.read("{}/files/rules.yaml".format(file.modpath()))
    }
}
