"""
Secrets for homerun2-backstage-catcher
"""

import base64
import labels

config = labels.config

# Redis password, rendered only when set
secretRedis = {
    apiVersion: "v1"
    kind: "Secret"
    metadata: {
        name: "{}-redis".format(config.name)
        namespace: config.namespace
        labels: labels.commonLabels
    }
    type: "Opaque"
    data: {
        password: base64.encode(config.redisPassword)
    }
} if config.redisPassword else None

# Backstage service token (BACKSTAGE_TOKEN), rendered only when set;
# otherwise the Secret backstageTokenSecret comes from elsewhere.
secretToken = {
    apiVersion: "v1"
    kind: "Secret"
    metadata: {
        name: config.backstageTokenSecret
        namespace: config.namespace
        labels: labels.commonLabels
    }
    type: "Opaque"
    data: {
        token: base64.encode(config.backstageToken)
    }
} if config.backstageToken else None
