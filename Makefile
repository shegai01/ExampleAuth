.PHONY:run

PORT:=50051

run:
	go run ./cmd/main.go
client:
	go run ./client/client.go
stop:
	@fuser -k ${PORT}/tcp

proto_gen:
	protoc --go_out=. --go-grpc_out=. ./api/auth.proto
	protoc --go_out=. --go-grpc_out=. ./api/access_v1.proto


install-deps:
	GOBIN=$(LOCAL_BIN) go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.28.1
	GOBIN=$(LOCAL_BIN) go install -mod=mod google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.2
	GOBIN=$(LOCAL_BIN) go install github.com/envoyproxy/protoc-gen-validate@v0.10.1
