#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
: "${VERSION:=update-$(date +%s)}"
export VERSION
compose() { docker compose -f compose.ha.yaml "$@"; }
echo "Building VERSION=$VERSION"
compose build app-a
for service in app-a app-b; do
    echo "Updating $service"
    compose up -d --no-deps --force-recreate "$service"
    id=$(compose ps -q "$service")
    attempts=0
    while :; do
        status=$(docker inspect --format '{{.State.Health.Status}}' "$id")
        [ "$status" = healthy ] && break
        attempts=$((attempts + 1))
        if [ "$attempts" -ge 60 ]; then
            echo "$service did not become healthy (status: $status)" >&2
            exit 1
        fi
        sleep 1
    done
    # nginx resolves Compose service names at startup/reload, not continuously.
    compose exec -T nginx nginx -s reload
    echo "$service healthy"
done
echo "Update complete: VERSION=$VERSION"
