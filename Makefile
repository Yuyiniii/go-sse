.PHONY: run build test test-race fmt lint clean proto

run:
	go run ./cmd/server/

build:
	go build -o bin/server ./cmd/server/

test:
	go test ./...

test-race:
	go test -race ./...

fmt:
	gofmt -w .

lint:
	golangci-lint run ./...

clean:
	rm -rf bin/

# Regenerate gRPC code from service.proto (requires protoc and plugins)
proto:
	protoc --go_out=. --go_opt=paths=source_relative \
	       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
	       internal/api/grpc/service.proto
