.PHONY: dev api web test build docker

dev:
	npm run dev

api:
	go run ./cmd/server

web:
	npm --prefix web run dev

test:
	go test ./...
	npm --prefix web test -- --run

build:
	npm --prefix web run build
	go build ./cmd/server

docker:
	docker compose up --build
