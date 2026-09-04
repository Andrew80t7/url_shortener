COMPOSE ?= docker compose
MIGRATE_DATABASE_URL ?= postgres://url_shortener:url_shortener@postgres:5432/url_shortener?sslmode=disable
MIGRATE = $(COMPOSE) run --rm migrate -path=/migrations -database "$(MIGRATE_DATABASE_URL)"

.PHONY: fmt test vet build check migrate-up migrate-down migrate-version

fmt:
	gofmt -w $$(find . -name '*.go' -not -path './vendor/*')

test:
	go test ./...

vet:
	go vet ./...

build:
	go build ./...

check: fmt test vet build

migrate-up:
	$(MIGRATE) up

migrate-down:
	$(MIGRATE) down 1

migrate-version:
	$(MIGRATE) version
