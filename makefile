.PHONY: run build test docker-up docker-down

run:
	go run .

build:
	go build -o bin/server .

test:
	go test ./...

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down
