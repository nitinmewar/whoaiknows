.PHONY: frontend build test run dev

frontend:
	cd frontend && npm run build

build: frontend
	go build -o geo ./cmd/geo

# -p 1: the db, api and worker tests share one Postgres and truncate the same
# tables, so their binaries must not run at the same time.
test:
	go vet ./... && go test -p 1 ./...

run: build
	DATABASE_URL=postgres://geo:geo@localhost:5433/geo ./geo serve

dev:
	cd frontend && npm run dev
