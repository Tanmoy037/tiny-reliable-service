# Tiny reliable service

A Go HTTP service with local restart and rolling-update demos.

## Requirements

Docker with Compose v2, `make`, and `curl`. Go is not needed on the host.

## Quick start

```sh
make up
make health
```

The health command returns:

```json
{"status":"ok"}
{"status":"ready"}
```

Run `docker compose ps` and check that `app` shows `healthy`. The service listens on port 8080.

| Endpoint | Behavior |
| --- | --- |
| `GET /healthz` | Returns liveness status. |
| `GET /readyz` | Returns readiness status, or 503 while draining. |
| `GET /hello?name=Ada` | Returns a greeting, version, and host. The name defaults to `world` and is capped at 64 characters. |
| `POST /crash` | Exits the process; enabled only in the single-service demo. |

## It comes back by itself

```sh
make crash-demo
```

Observed output:

```text
Healthy; RestartCount: 0 -> 1
```

Compose uses `restart: unless-stopped`, and the image HEALTHCHECK calls the binary's `-healthcheck` flag to check liveness.

## Updating without dropping requests

```sh
make ha-demo
```

Observed output from one run (the generated version and request count vary):

```text
app-a healthy
app-b healthy
Update complete: VERSION=update-...
Total requests: 388; non-200 responses: 0
```

A second run with `VERSION=v2 make ha-demo` returned 336 requests and zero non-200 responses. Both replicas then returned version `v2` on port 8081. This local test does not guarantee zero failures under every condition.

- On shutdown, readiness flips to draining and the process keeps serving for `SHUTDOWN_DELAY` (default `3s`) before `Shutdown`.
- nginx retries a failed upstream on the other replica.
- Replicas are replaced one at a time. Each must become healthy before nginx reloads to pick up the new container IP and the next replica is replaced.

Run `make ha-down` to clean up the HA stack, and `make down` to stop the single-service stack.

## Tests

Run `make test`. It runs Go tests in a container and checks liveness, readiness before and during draining, greetings and name truncation, and the disabled crash endpoint.

## Alerting

Page on sustained `/hello` error-rate SLO burn because failed requests consume the availability budget and affect users. Also alert on repeated container restarts because they can precede an outage. Thresholds and recovery steps are in [RUNBOOK.md](RUNBOOK.md).

## Design notes

- The image is distroless and runs as nonroot. The application container has a read-only root filesystem and dropped capabilities.
- The binary provides its own health check, so the runtime image does not need curl.
- The service uses only the Go standard library and writes JSON logs.

## What I'd change with more time

- Docker restarts a process that exits, but not a hung process. On Kubernetes, add a liveness probe.
- Replace nginx's passive checks with active readiness checks, such as Kubernetes readiness probes or a load balancer that polls `/readyz`, so draining instances stop receiving traffic before shutdown.
