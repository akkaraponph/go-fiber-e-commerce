.PHONY: run build test

run:
	go run ./cmd

build:
	go build -o bin/store ./cmd

test:
	go test -p 1 ./... -cover
