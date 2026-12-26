HOSTNAME=registry.terraform.io
NAMESPACE=taromurata
NAME=verkada
BINARY=terraform-provider-${NAME}
VERSION=0.1.0
OS_ARCH=$(shell go env GOOS)_$(shell go env GOARCH)

.PHONY: default build install test fmt vet sync-api clean

default: build

build:
	go build -o ${BINARY} .

install: build
	mkdir -p ~/.terraform.d/plugins/${HOSTNAME}/${NAMESPACE}/${NAME}/${VERSION}/${OS_ARCH}
	cp ${BINARY} ~/.terraform.d/plugins/${HOSTNAME}/${NAMESPACE}/${NAME}/${VERSION}/${OS_ARCH}/${BINARY}_v${VERSION}

test:
	go test -v -race ./...

sync-api:
	go run ./cmd/verkada-gen -out .
	gofmt -s -w internal/client/catalog_gen.go

fmt:
	gofmt -s -w .

vet:
	go vet ./...

clean:
	rm -f ${BINARY}
