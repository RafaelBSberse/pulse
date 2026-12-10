VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

.PHONY: all web build test test-go test-web run dev docker pack clean

all: build

# Build the Vue app and copy it where the Go binary embeds it from.
web:
	cd web && npm ci && npm run build
	find internal/webui/dist -mindepth 1 ! -name .gitkeep -delete
	cp -r web/dist/. internal/webui/dist/

build: web
	CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=$(VERSION)" -o bin/pulso ./cmd/pulso

test: test-go test-web

test-go:
	go vet ./...
	go test -race ./...

test-web:
	cd web && npm ci && npm run typecheck && npm test

run: build
	PULSO_DATA=./data ./bin/pulso

# Two terminals: `make dev-api` and `make dev-web` (Vite proxies /api to :8080).
dev-api:
	PULSO_DATA=./data go run ./cmd/pulso
dev-web:
	cd web && npm run dev

docker:
	docker build --build-arg VERSION=$(VERSION) -t pulso:latest .

# Regenerate the content pack from the markdown source of the training plan.
pack:
	python3 tools/docpack/build_pack.py tools/docpack/source.md py internal/pack/data/rhythm-guitar-voice.json

clean:
	rm -rf bin web/dist
	find internal/webui/dist -mindepth 1 ! -name .gitkeep -delete
