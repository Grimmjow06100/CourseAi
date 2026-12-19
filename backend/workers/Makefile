DATABASE_URL ?= postgresql://course_ai:course_ai_password@localhost:5433/course_ai?sslmode=disable
export DATABASE_URL

.PHONY: tools lint test test-race test-integration run-worker build sqlc-generate sqlc-vet

tools:
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1
	go install honnef.co/go/tools/cmd/staticcheck@v0.8.2

lint:
	go vet ./...
	staticcheck ./...
	sqlc vet

test:
	go test ./...

test-race:
	go test -race ./...

test-integration: export COURSE_AI_INTEGRATION_TEST := 1
test-integration:
	go test -count=1 -tags=integration ./tests/integration/...

run-worker:
	go run ./cmd/worker

build:
	go build -o bin/course-ai-worker ./cmd/worker

sqlc-generate:
	sqlc generate

sqlc-vet:
	sqlc vet
