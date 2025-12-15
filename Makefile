.PHONY: build test test-unit test-integration coverage run-server run-client docker-build docker-up docker-down docker-test clean

build:
	go build -o bin/server ./cmd/server
	go build -o bin/client ./cmd/client

test: test-unit test-integration

test-unit:
	go test ./internal/... -v -count=1

test-integration:
	go test ./internal/tests/... -v -count=1

coverage:
	go test ./internal/... -coverprofile=coverage.out -covermode=atomic
	go tool cover -func=coverage.out
	go tool cover -html=coverage.out -o coverage.html

run-server:
	go run ./cmd/server

run-client:
	go run ./cmd/client

docker-build:
	docker compose build

docker-up:
	docker compose up -d server

docker-down:
	docker compose down

docker-run-client:
	docker compose run --rm client

docker-test:
	docker compose up --build --abort-on-container-exit --exit-code-from client

clean:
	rm -rf bin/ coverage.out coverage.html
	docker compose down --rmi local
