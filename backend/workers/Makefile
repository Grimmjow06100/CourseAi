.PHONY: tools lint test test-race run-worker build

tools:
	go install honnef.co/go/tools/cmd/staticcheck@v0.8.2

lint:
	go vet ./...
	staticcheck ./...

test:
	go test ./...

test-race:
	go test -race ./...

run-worker:
	go run ./cmd/worker

build:
	go build -o bin/course-ai-worker ./cmd/worker
