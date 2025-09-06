
# pbft-grpc-toy

Minimal **PBFT** (Practical Byzantine Fault Tolerance) prototype in Go with a **gRPC transport**.
Runs a 4-node cluster (`f=1`) with **pre-prepare → prepare → commit** and a toy **view-change timeout**.

> ⚠️ Educational only. Not production-safe.

## Quick start

### 0) Requirements
- Go 1.21+
- `protoc` (Protocol Buffers compiler)
- Go plugins:
  ```bash
  go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
  go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
  export PATH="$PATH:$(go env GOPATH)/bin"
  ```

### 1) Generate gRPC stubs
```bash
make proto
```

### 2) Run the 4-node demo
```bash
go run ./cmd/simgrpc
```

### 3) Run tests (happy path)
```bash
go test ./... -v
```

Expected demo output excerpt:
```
node=1: PREPARE quorum=3/3 for digest=...
node=3: COMMIT quorum=3/3  seq=1 view=0  -> applied "transfer:alice->bob:5"
ALL NODES DECIDED seq=1
```

## Layout
```
.
├── cmd/simgrpc/main.go        # Entrypoint that boots 4 gRPC servers + clients
├── internal/pbft/*.go         # PBFT logic (node, log, view, types)
├── internal/transport/grpc/*.go  # gRPC server/client transport
├── proto/pbft.proto           # RPC definitions (generate with `make proto`)
├── pbft_test.go               # E2E test using local gRPC transport
├── Makefile
└── .github/workflows/go.yml   # CI: installs protoc + plugins, generates, builds, tests
```

## Design notes
- **Transport:** Nodes exchange phase messages via gRPC RPCs (`SendPrePrepare`, `SendPrepare`, `SendCommit`).
- **Quorums:** With `n=3f+1`, prepares/commits require `2f+1` (`n=4` → quorum=3).
- **View change:** Simplified timeout-based primary rotation.
- **Crypto:** Omitted. A SHA-256 digest stands in for signed request hash.

## License
MIT
