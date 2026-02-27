.PHONY: build run clean lint test

BINARY_NAME=cloud-tui

build:
	go build -o $(BINARY_NAME) .

run:
	go run .

clean:
	rm -f $(BINARY_NAME)
	go clean

lint:
	go vet ./...

test:
	go test ./...

install:
	go install .
