.PHONY: run test swag docker

run:
	go run ./cmd/api

test:
	go test ./...

swag:
	/Users/sent128/go/bin/swag init -g cmd/api/main.go -o docs --parseDependency --parseInternal

docker:
	docker compose up --build
