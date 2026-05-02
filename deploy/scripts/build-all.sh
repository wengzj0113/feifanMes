#!/bin/bash
set -e

SERVICES="api-gateway user-center order-center notification-center data-center"
PROJECT_ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
OUTPUT_DIR="$PROJECT_ROOT/deploy/docker/bin"

echo "=== feifanMES Build All ==="
echo "Project root: $PROJECT_ROOT"
echo "Output dir: $OUTPUT_DIR"
echo ""

mkdir -p "$OUTPUT_DIR"

for svc in $SERVICES; do
    echo ">> Building $svc..."
    cd "$PROJECT_ROOT/services/$svc"
    CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o "$OUTPUT_DIR/$svc" ./cmd/
    echo "   Done: $OUTPUT_DIR/$svc"
    cd "$PROJECT_ROOT"
done

echo ""
echo "=== All services built successfully ==="
ls -lh "$OUTPUT_DIR/"
