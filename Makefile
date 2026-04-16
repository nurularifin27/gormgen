.PHONY: build install tidy lint

build:
	go build -ldflags="-s -w" -o gormgen .

install:
	go install .

tidy:
	go mod tidy

lint:
	golangci-lint run ./...

# Contoh penggunaan setelah build
example-entity:
	./gormgen entity --dsn "$(DATABASE_URL)"

example-query:
	./gormgen query --dsn "$(DATABASE_URL)"

example-all:
	./gormgen all --dsn "$(DATABASE_URL)"
