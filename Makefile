.PHONY: build test lint vet verify clean install

BINARY := thermalprint
MODULE := github.com/kakkoyun/thermalprint

build:
	go build -o $(BINARY) ./cmd/thermalprint/

install:
	go install ./cmd/thermalprint/

test:
	go test -race ./...

test-integration:
	sudo go test -tags=integration -race ./transport/

cover:
	go test -cover ./...

vet:
	go vet ./...

lint:
	golangci-lint run ./...

fmt:
	gofmt -w .
	goimports -w .

verify: vet lint test

clean:
	rm -f $(BINARY)
