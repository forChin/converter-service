.PHONY: build run docker test

BINARY=converter-service

build:
	go build -o $(BINARY) ./cmd/converter-service

# Load .env vars into environment and run the Go binary
run:
	export $$(cat .env | xargs) && ./$(BINARY)

docker:
	docker build -t converter-service:latest .

test:
	go test -v ./...
