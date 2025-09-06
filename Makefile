
.PHONY: proto run-grpc test vet

PROTOC       ?= protoc
PROTOC_GEN   ?= $(shell go env GOPATH)/bin/protoc-gen-go
PROTOC_GRPC  ?= $(shell go env GOPATH)/bin/protoc-gen-go-grpc

proto:
	@which $(PROTOC) >/dev/null || (echo "Install protoc first"; exit 1)
	@[ -x "$(PROTOC_GEN)" ] || (echo "Install protoc-gen-go"; exit 1)
	@[ -x "$(PROTOC_GRPC)" ] || (echo "Install protoc-gen-go-grpc"; exit 1)
	$(PROTOC) -I proto --go_out=paths=source_relative:./ 	  --go-grpc_out=paths=source_relative:./ proto/pbft.proto

run-grpc:
	go run ./cmd/simgrpc

test:
	go test ./... -v

vet:
	go vet ./...
