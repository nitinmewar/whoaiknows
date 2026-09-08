frontend:
	cd frontend && npm run build

build: frontend
	go build -o geo ./cmd/geo

test:
	go vet ./... && go test ./...

run: build
	DATABASE_URL=postgres://geo:geo@localhost:5433/geo ./geo serve

dev:
	cd frontend && npm run dev
