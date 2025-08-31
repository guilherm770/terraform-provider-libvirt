HOSTNAME=local.dev
NAMESPACE=hashicorp
NAME=libvirt
BINARY=terraform-provider-${NAME}
VERSION=1.0.0
OS_ARCH=linux_amd64

# Detectar OS automaticamente
UNAME_S := $(shell uname -s)
ifeq ($(UNAME_S),Linux)
    OS_ARCH = linux_amd64
endif
ifeq ($(UNAME_S),Darwin)
    OS_ARCH = darwin_amd64
endif

default: install

deps:
	go mod tidy
	go mod download

build: deps
	go build -o ${BINARY} -ldflags="-X main.version=${VERSION}"

release:
	GOOS=linux GOARCH=amd64 go build -o ${BINARY}_${VERSION}_linux_amd64 -ldflags="-X main.version=${VERSION}"
	GOOS=darwin GOARCH=amd64 go build -o ${BINARY}_${VERSION}_darwin_amd64 -ldflags="-X main.version=${VERSION}"
	GOOS=windows GOARCH=amd64 go build -o ${BINARY}_${VERSION}_windows_amd64.exe -ldflags="-X main.version=${VERSION}"

install: build
	mkdir -p ~/.terraform.d/plugins/${HOSTNAME}/${NAMESPACE}/${NAME}/${VERSION}/${OS_ARCH}
	mv ${BINARY} ~/.terraform.d/plugins/${HOSTNAME}/${NAMESPACE}/${NAME}/${VERSION}/${OS_ARCH}

test: deps
	go test -v ./...

testacc: deps
	TF_ACC=1 go test -v ./internal/provider/... -timeout 120m

fmt:
	go fmt ./...

vet: deps
	go vet ./...

clean:
	rm -f ${BINARY}
	rm -f ${BINARY}_*
	go clean

docs:
	go generate ./...

validate: fmt vet
	go mod verify

.PHONY: build install test testacc fmt vet clean docs deps validate default release
