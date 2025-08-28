.PHONY: build run docker test

BINARY=converter-service

build:
	go build -o $(BINARY) ./cmd/converter-service

run: build
	./$(BINARY)

docker:
	docker build -t converter-service:latest .

test:
	go test -v ./...
