.PHONY: run test swag docker

run:
	go run ./cmd/api

test:
	go test ./...

swag:
	swag init -g cmd/api/main.go -o docs --parseDependency --parseInternal

docker:
	docker compose up --build
