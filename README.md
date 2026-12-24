# Castle

Castle is the central server and web interface for Criteria workflow agents.

This repository contains:

- `castle/`: a Go Connect/gRPC server backed by SQLite.
- `parapet/`: a React and TypeScript web UI for run observation and control.
- `compose.local.yml`: the local persistent Castle deployment.

## Migration Status

Castle and Parapet were extracted with their relevant history from the unpublished Overlord prototype. Executor, adapter, and workflow-engine code has been removed because Criteria replaces Overseer.

The migration to the immutable `github.com/brokenbots/criteria/sdk` wire contract is complete: Castle serves the `criteria.v1` services from that SDK, and its console surfaces (`castle.v1`) live in `proto/castle/v1`. The temporary `overlord.v1` schema and `shared/sdk/overseer` adapter package have been removed. The SDK is currently pinned conceptually to Criteria commit `82a0a7c56cdc` (`v0.0.0-20261223224243-82a0a7c56cdc`).

## Development

Requirements:

- Go 1.27+
- Node.js 22+
- Buf
- Docker for container validation

```sh
make bootstrap
make ci
```

Run Castle locally:

```sh
make dev-castle
```

Run Castle in Docker with persistent SQLite storage:

```sh
make compose-up
```

Parapet can be started separately with `make dev-parapet`.

## Container Image and Cluster Deployment

Castle lives at `https://github.com/brokenbots/castle` and the Castle server
image is built from the repo-root `Dockerfile.castle`: a multi-stage build
that compiles `./cmd/castle` with Go and ships it as a non-root Alpine image
with a persistent `/data` volume.

```sh
# Build and publish to the cluster-local registry consumed by the
# Kubernetes deployment (see below):
docker build -f Dockerfile.castle -t localhost:5000/castle:dev .
docker push localhost:5000/castle:dev
```

`make docker-build` builds the same image locally as `castle:dev`, and
`make compose-up` runs it through `compose.local.yml`. Images are published
to the local registry as `localhost:5000/castle` using a moving `dev` tag
plus numbered release tags (`v3` through `v10` to date).

Castle is a **hard deployment requirement** for the workflow runner
deployment in
[github.com/brokenbots/workflow-example](https://github.com/brokenbots/workflow-example):
its `k8s/04-castle.yaml` runs this image as a single-replica Deployment
(pinned to `localhost:5000/castle:dev`), and its `criteria-k8s` operator
reconciles per-scope adapter pods from the Castle event stream and fails
closed when Castle is not reachable. Without `--castle-addr`, per-scope
adapter reconcile stays disabled:
`castle observation disabled; per-scope adapter reconcile requires
--castle-addr (castle is the only lifecycle source since CRI-135)`
(`criteriarun_controller.go:322`). `provision_wanted` adapter-lifecycle
events reach the operator only through Castle since the `events.ndjson`
dual-write was retired, so runs with per-scope sessions cannot progress
without a reachable Castle; non-per-scope runs tolerate a disabled Castle.

## Target Architecture

Castle will implement `criteria.v1.CriteriaService` for long-lived agents and `criteria.v1.ServerService` for Parapet and operator clients. Workflow assignments remain on Criteria's Control stream. The local Compose acceptance system will run one Castle container, two labeled Criteria agent containers, and an independent submission/watch client.
