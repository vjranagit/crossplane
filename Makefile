.PHONY: build install test clean

build:
	go build -o bin/provider ./cmd/provider

install: build
	cp bin/provider ~/bin/provider

test:
	go test ./... -v

clean:
	rm -rf bin/
	rm -f state.db

fmt:
	go fmt ./...

lint:
	golangci-lint run ./...
