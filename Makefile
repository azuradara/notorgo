.PHONY: build web dev fmt generate lint test

build: web
	go build -o bin/ ./cmd/...

web:
	cd web && pnpm install --frozen-lockfile && pnpm build

dev:
	docker compose -f ops/compose.yaml up -d --wait

fmt:
	golangci-lint fmt
	cd web && pnpm fmt

generate:
	go generate ./...

lint:
	golangci-lint run
	cd web && pnpm check

test:
	go test ./...
