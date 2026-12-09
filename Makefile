BIN := upgradetrace
PKG := github.com/upgrade-trace/upgradetrace

.PHONY: build test vet lint clean run

build:
	go build -o $(BIN) ./cmd/upgradetrace

test:
	go test ./...

vet:
	go vet ./...

lint: vet
	@command -v golangci-lint >/dev/null && golangci-lint run ./... || echo "golangci-lint not installed; ran go vet only"

run: build
	./$(BIN) serve

clean:
	rm -f $(BIN) coverage.txt

coverage:
	go test -coverprofile=coverage.txt ./...
	go tool cover -func=coverage.txt | tail -1

version := $(shell date +%Y%m%d)-$(shell git rev-parse --short HEAD)

release: build
	cp $(BIN) dist/$(BIN)-$(version) 2>/dev/null || (mkdir -p dist && cp $(BIN) dist/$(BIN)-$(version))
