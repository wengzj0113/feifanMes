#!/bin/bash
set -e

echo "=== Deploying feifanMES to Kubernetes ==="

NAMESPACE="feifan-mes"
K8S_DIR="$(cd "$(dirname "$0")/../k8s" && pwd)"

if ! kubectl get namespace "$NAMESPACE" &>/dev/null; then
    echo ">> Creating namespace $NAMESPACE..."
    kubectl apply -f "$K8S_DIR/namespace.yaml"
fi

echo ">> Applying all K8s resources..."
kubectl apply -k "$K8S_DIR"

echo ""
echo ">> Waiting for deployments to roll out..."

for deploy in api-gateway user-center order-center notification-center data-center; do
    echo "   Waiting for $deploy..."
    kubectl rollout status "deployment/$deploy" -n "$NAMESPACE" --timeout=300s
done

echo ""
echo ">> Checking pod status..."
kubectl get pods -n "$NAMESPACE"

echo ""
echo "=== Deployment complete ==="
echo "Ingress: https://mes.feifan.com"
echo "To check logs: kubectl logs -n feifan-mes deployment/<service-name>"
