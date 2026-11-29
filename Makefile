.PHONY: run build test vet fmt tidy clean docker preview

run:
	go run ./cmd/readkit

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X readkit/internal/core.Version=$(VERSION)

build:
	go build -trimpath -ldflags="$(LDFLAGS)" -o bin/readkit ./cmd/readkit

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w ./cmd ./internal

tidy:
	go mod tidy

clean:
	go clean
	rm -rf bin

preview:
	go run ./cmd/genpreview

docker:
	docker build --build-arg VERSION=$(VERSION) -f deploy/Dockerfile -t readkit:local .
