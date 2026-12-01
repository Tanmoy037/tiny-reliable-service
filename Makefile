.PHONY: help up down logs ps health test crash-demo ha-up ha-down ha-demo
help:
	@printf '%s\n' 'up / down       Start / stop the single service' 'logs / ps       Show logs / container status' 'health          Check liveness and readiness' 'test            Run Go tests in Docker' 'crash-demo      Demonstrate automatic restart' 'ha-up / ha-down Start / stop the HA stack' 'ha-demo         Run traffic during a rolling update'
up:
	docker compose up -d --build
down:
	docker compose down
logs:
	docker compose logs -f
ps:
	docker compose ps
health:
	curl -fsS localhost:8080/healthz
	curl -fsS localhost:8080/readyz
test:
	docker run --rm -v "$(CURDIR):/src" -w /src golang:1.23-alpine go test ./...
crash-demo:
	@set -eu; id=$$(docker compose ps -q app); test -n "$$id" || { echo 'Run make up first'; exit 1; }; \
	before=$$(docker inspect --format '{{.RestartCount}}' "$$id"); \
	curl -sS -X POST --max-time 3 localhost:8080/crash >/dev/null 2>&1 || true; \
	i=0; while :; do \
	  after=$$(docker inspect --format '{{.RestartCount}}' "$$id"); status=$$(docker inspect --format '{{.State.Health.Status}}' "$$id"); \
	  if [ "$$after" -gt "$$before" ] && [ "$$status" = healthy ]; then echo "Healthy; RestartCount: $$before -> $$after"; break; fi; \
	  i=$$((i+1)); [ "$$i" -lt 60 ] || { echo 'Restart did not become healthy'; exit 1; }; sleep 1; \
	done
ha-up:
	docker compose -f compose.ha.yaml up -d --build --wait
ha-down:
	docker compose -f compose.ha.yaml down
ha-demo: ha-up
	@set -u; load_dir=$$(mktemp -d "$${TMPDIR:-/tmp}/tiny-service-load.XXXXXX"); stop_file="$$load_dir/stop"; \
	STOP_FILE="$$stop_file" ./scripts/load.sh 1800 & load_pid=$$!; sleep 1; \
	if ./scripts/rolling-update.sh; then update_status=0; else update_status=$$?; fi; \
	touch "$$stop_file"; \
	if wait $$load_pid; then load_status=0; else load_status=$$?; fi; \
	rm -rf "$$load_dir"; \
	[ "$$update_status" -eq 0 ] && [ "$$load_status" -eq 0 ]
