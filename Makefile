.PHONY: swagger build run

GO := go
BINARY := tmp/main

swagger:
	$(GO) tool swag init -g main.go -o docs --parseDependency --parseInternal

build: swagger
	$(GO) build -o $(BINARY) .

run: build
	./$(BINARY)
