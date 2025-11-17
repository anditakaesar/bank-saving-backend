MIGRATE = migrate
MIGRATIONS_DIR = db/migrations
DB_URL ?= postgres://postgres:password@localhost:5432/bank_saving?sslmode=disable

migrate-new:
	@if [ -z "$(name)" ]; then \
		echo "ERROR: migration name required: make migrate-new name=xyz"; \
		exit 1; \
	fi
	$(MIGRATE) create -ext sql -dir $(MIGRATIONS_DIR) -seq $(name)

migrate-up:
	$(MIGRATE) -path $(MIGRATIONS_DIR) -database "$(DB_URL)" up

migrate-down:
	$(MIGRATE) -path $(MIGRATIONS_DIR) -database "$(DB_URL)" down

run:
	go run ./cmd/api

tidy:
	go mod tidy

fmt:
	go fmt ./...

test:
	go test ./... -cover
