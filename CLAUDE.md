# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
# Build Docker image (contains both api and worker binaries)
make build

# Deploy to local Docker Desktop Kubernetes cluster (build + apply manifests + rollout restart)
make deploy

# Apply only the K8s manifests without rebuilding
make apply

# Tail API logs
make logs

# Show logs of the most recent worker Job pod
make worker-logs

# Delete all resources (entire namespace)
make clean

# Send a sample ingest payload
make test-ingest

# Trigger report generation
make test-report

# Regenerate testdata/ingest_1000.json
make gen-testdata

# Send the large test payload (1000 works, 5000 usages) to the API
make ingest-testdata
```

Go commands:
```bash
go build ./...
go test ./...
go test ./store/...          # run tests in a specific package
go mod tidy
```

The API is exposed at `NodePort 30080` in the local cluster.

## Architecture

This is a proof-of-concept for **Kubernetes Job-based async processing** in Go. It consists of two binaries built into a single Docker image:

### Two binaries, one image

- **`cmd/api`** — HTTP API server. Handles ingestion of music work/usage data and triggers report generation by spawning Kubernetes Jobs.
- **`cmd/worker`** — Short-lived worker process. Queries for unreported usages, calculates royalty values, writes reports, then exits. Designed to run as a K8s Job (not a long-running service).

### Request flow

1. `POST /ingest` — Receives works (music tracks) with their IP (intellectual property) holders and usages (which source played it and when). Upserts everything to Postgres.
2. `POST /reports/generate` — Creates a Kubernetes `batch/v1 Job` via the K8s API. The job runs the worker binary.
3. Worker runs: fetches all usages not yet linked to a `report_row`, groups by source, computes `(duration_seconds / 3600) * source.value_multiplier`, and writes a report + report_rows in a transaction. Re-runs are idempotent via `ON CONFLICT DO NOTHING`.

### K8s Job configuration

`jobs/jobs.go` creates jobs with `GenerateName: "report-gen-"`, `BackoffLimit: 2`, `TTLSecondsAfterFinished: 300`. The worker pod reads `DB_DSN` from the `poc-k8s-jobs-secret` K8s Secret. `ImagePullPolicy: PullNever` — relies on locally built image loaded into Docker Desktop.

The API uses in-cluster config when running in K8s, falling back to `~/.kube/config` for local development (no local running without a cluster).

### Database

Postgres is deployed in-cluster (`k8s/postgres.yaml`). Migrations run automatically on API startup via `golang-migrate` with embedded SQL files (`db/migrations/`). Sources (streaming/radio platforms with value multipliers) are seeded in migration `000002`.

Key schema relationships: `works` ←→ `ips` (many-to-many via `work_ips`), `usages` links `works` + `sources`, `report_rows` links `reports` + `usages`. A usage without a `report_row` is considered "unreported".

### Package layout

- `models/` — plain structs, no logic
- `store/` — all SQL queries (`*sql.DB` wrapper)
- `handlers/` — HTTP handlers (thin, delegate to store or jobs client)
- `jobs/` — Kubernetes Job creation
- `db/` — connection + auto-migration
- `scripts/` — development utilities (not part of the application); `gen-testdata` generates a large ingest payload