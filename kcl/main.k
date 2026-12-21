"""
Main entry point for homerun2-backstage-catcher Kubernetes deployment
Imports all resources and exports manifests
"""

import serviceaccount
import configmap
import secret
import deploy
import service
import httproute

# Export all manifests (filter out None values).
# Namespace is NOT emitted: several homerun2 Applications share one
# namespace, and one of them owning the Namespace lets its prune delete it
# under the others. The consuming Application uses CreateNamespace=true.
manifests = [
    m for m in [
        serviceaccount.serviceAccount
        configmap.configMap
        configmap.rulesConfigMap
        secret.secretRedis
        secret.secretToken
        deploy.deployment
        service.service
        httproute.httproute
    ] if m
]
