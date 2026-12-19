FROM golang:1.27.4-alpine AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/course-ai-worker ./cmd/worker

FROM alpine:3.22

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S courseai \
    && adduser -S -G courseai courseai
WORKDIR /app
COPY --from=builder /out/course-ai-worker /app/course-ai-worker
COPY --chown=courseai:courseai prompts /app/prompts

ENV PROMPTS_DIR=/app/prompts
USER courseai
EXPOSE 8081
CMD ["/app/course-ai-worker"]
