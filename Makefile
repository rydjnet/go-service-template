BIN=dhb_auth
MAIN=./cmd/$(BIN)

.PHONY: run build test tidy lint

run:
	go run $(MAIN)

build:
	go build -o bin/$(BIN) $(MAIN)

test:
	go test ./...

tidy: 
	go mod tidy

lint:
	golangci-lint run ./...
