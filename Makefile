REPO = github.com/miqdadyyy

http:
	GOPRIVATE=${REPO} go run ./cmd/http/

worker:
	GOPRIVATE=${REPO} go run ./cmd/worker/

cli:
	GOPRIVATE=${REPO} go run ./cmd/cli/

build-http:
	GOPRIVATE=${REPO} go build -o ./http ./cmd/http/

build-nsq:
	GOPRIVATE=${REPO} go build -o ./nsq ./cmd/nsq/

build-cli:
	GOPRIVATE=${REPO} go build -o ./cli ./cmd/cli/

wire:
	wire gen ./...

proto-gen:
	protoc --proto_path=api/grpc --go_out=api/grpc --go_opt=paths=source_relative --go-grpc_out=api/grpc --go-grpc_opt=paths=source_relative ./api/grpc/*.proto

lint:
	golangci-lint run ./...

coverage-clear:
	rm -rf coverage.out coverage.log

coverage-total:
	go tool cover -func coverage.out | grep total | awk '{print "\nTotal coverage: ", $$3}'

coverage-test:
	go test -race `go list ./... | grep -v "cmd/" | grep -v "pkg/" | grep -v "tools/" | grep -v "internal/constant" | grep -v "internal/entity"` -coverprofile=coverage.out

cover: coverage-clear coverage-test coverage-total

mod:
	go mod download

swag:
	swag init -g cmd/http/main.go -o docs/http --parseDependency
