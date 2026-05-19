.PHONY: build test run

build:
	go build ./cmd/rez/

test:
	go test ./...

run:
	go run ./cmd/rez
