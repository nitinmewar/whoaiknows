.PHONY: frontend build test testdb run dev

TEST_DSN ?= postgres://geo:geo@localhost:5433/geo_test

frontend:
	cd frontend && npm run build

build: frontend
	go build -o geo ./cmd/geo

# Tests truncate every table they touch, so they get their own database: the
# dev one keeps its accounts and ratings. -p 1 because the db and api tests
# still share geo_test and must not run at the same time.
testdb:
	@docker compose exec -T db psql -U geo -d geo -tAc "SELECT 1 FROM pg_database WHERE datname = 'geo_test'" | grep -q 1 \
		|| docker compose exec -T db psql -U geo -d geo -c "CREATE DATABASE geo_test"

test: testdb
	go vet ./... && DATABASE_URL=$(TEST_DSN) go test -p 1 ./...

run: build
	DATABASE_URL=postgres://geo:geo@localhost:5433/geo ./geo serve

dev:
	cd frontend && npm run dev
