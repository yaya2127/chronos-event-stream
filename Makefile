.PHONY: all build test bench lint clean run docker-build docker-up

BINARY_NAME=chronos-server

all: test build

build:
	go build -o bin/$(BINARY_NAME) -v ./cmd/chronos

test:
	go test -v -race ./...

bench:
	go test -bench=. -benchmem ./...

lint:
	go vet ./...

clean:
	rm -rf bin/ data/ coverage.out

run: build
	./bin/$(BINARY_NAME) -config config/config.json

docker-build:
	docker build -t chronos-event-stream:latest .

docker-up:
	docker-compose up -d --build
