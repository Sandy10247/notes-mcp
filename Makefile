BINARY := bin/notes-mcp

.PHONY: build serve start stop migrate test vet

build:
	mkdir -p bin
	go build -o $(BINARY) ./cmd/notes-mcp

serve: build
	./$(BINARY) serve

start: build
	./$(BINARY) start

stop: build
	./$(BINARY) stop

migrate: build
	./$(BINARY) migrate

test:
	go test ./...

vet:
	go vet ./...
