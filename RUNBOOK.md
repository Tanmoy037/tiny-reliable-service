# Availability runbook

## Alerts

- **Page on `/hello` error-rate SLO burn:** for an example 99.9% availability SLO, alert when the error rate exceeds 1% for 5 minutes. This is a 10x burn rate and means users are failing. Tune the threshold and minimum request volume for actual traffic.
- **Alert on crash loops:** more than 3 restarts for a container in 10 minutes. Repeated exits can lead to an outage.

These alerts require external metrics and alerting; the local demo does not install them.

## Runbook

1. Check status and logs. For the single service, run `docker compose ps`, `make health`, and `docker compose logs --tail=100 app`. For HA, run `docker compose -f compose.ha.yaml ps` and `docker compose -f compose.ha.yaml logs --tail=100`.
2. Run `curl -fsS localhost:8081/hello` for HA or `curl -fsS localhost:8080/hello` for the single service. Check the version and host. Look for crashes, bad configuration, resource pressure, or a recent rollout. Docker health checks liveness; nginx checks upstream failures passively.
3. If a rollout caused the problem, restore the previous source revision, preserving local work first, then run `VERSION=<previous> ./scripts/rolling-update.sh`. The script builds from the current source, so setting the old version label alone does not restore old code. Alternatively, redeploy the retained previous image through your deployment process.
4. Confirm the containers are healthy, `/hello` returns the expected version, errors and restarts have stopped, and the alert clears. For HA, run `./scripts/load.sh 30` to sample traffic.
