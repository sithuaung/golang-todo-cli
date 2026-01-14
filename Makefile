.PHONY: build install test clean run

build:
	@echo "Building gtd..."
	CGO_ENABLED=1 go build -tags "fts5" -o bin/gtd cmd/gtd/main.go
	@echo "Build complete! Binary at: bin/gtd"

install:
	@echo "Installing gtd to $(shell go env GOPATH)/bin..."
	CGO_ENABLED=1 go install -tags "fts5" ./cmd/gtd
	@echo "Installation complete!"
	@echo ""
	@echo "Make sure $(shell go env GOPATH)/bin is in your PATH"
	@echo "You can now run: gtd"

run:
	@echo "Running gtd..."
	CGO_ENABLED=1 go run -tags "fts5" cmd/gtd/main.go

test:
	@echo "Running tests..."
	go test -v ./...

clean:
	@echo "Cleaning up..."
	rm -rf bin/
	@echo "Clean complete!"

help:
	@echo "GTD - Golang Todo CLI"
	@echo ""
	@echo "Available targets:"
	@echo "  build    - Build the binary to bin/gtd"
	@echo "  install  - Install gtd to GOPATH/bin (run 'gtd' from anywhere)"
	@echo "  run      - Run the application"
	@echo "  test     - Run tests"
	@echo "  clean    - Remove build artifacts"
	@echo "  help     - Show this help message"
