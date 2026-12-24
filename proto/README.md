# proto/ — wire schemas

This directory holds the protobuf schema sources for Castle's wire surfaces:

```
proto/
  castle/v1/     # Castle-owned surfaces (human console, KB-102): archive, console,
                 # identity, projects
  criteria/v1/   # Criteria wire contract mirror: criteria, events, orchestrator,
                 # peer, server
```

The authoritative `criteria.v1` wire contract lives upstream in
[`github.com/brokenbots/criteria/sdk`](https://github.com/brokenbots/criteria/sdk);
Castle consumes the published Go module instead of regenerating `criteria.v1`
locally. Keep the local `proto/criteria/v1/` mirror in sync with the upstream
schema and do not extend it as a public API — new Criteria RPCs belong in the
Criteria repository.

Generated code is **checked in** so day-to-day builds do not require `buf`:

- Go ([buf.gen.go.yaml](../buf.gen.go.yaml), `castle.v1` only):
  [`../castle/gen/`](../castle/gen)
- TS ([buf.gen.yaml](../buf.gen.yaml), protobuf-es + connect-es, all
  surfaces): [`../parapet/packages/run-viewer/src/gen/`](../parapet/packages/run-viewer/src/gen)

Do not hand-edit generated files.

## Editing the schema

1. Edit the relevant `.proto` file(s) under `castle/v1/` (or keep the
   `criteria/v1/` mirror in line with the upstream schema).
2. Keep existing field numbers stable; never reuse numbers.
3. Run `make proto-lint` followed by `make proto` from the repo root.
4. Commit the `.proto` change together with the regenerated files under
   `castle/gen/` and `parapet/packages/run-viewer/src/gen/`.
5. CI enforces `buf lint` and a drift check (`make proto-check-drift`), plus
   wire compatibility against `main` (`make proto-check`).

## Tooling

Install [`buf`](https://buf.build/docs/installation) locally:

```bash
brew install bufbuild/buf/buf            # macOS
# or
go install github.com/bufbuild/buf/cmd/buf@latest
```

The TS plugin line is pinned in `buf.gen.yaml`; bump the protobuf-es and
connect-es plugin lines together so the generated code stays compatible with
one `@bufbuild/protobuf` + `@connectrpc/connect` version set.
