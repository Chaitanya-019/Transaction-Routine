# --- build stage ---
FROM golang:alpine AS builder

WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o server ./cmd/api

# --- run stage ---
# start fresh from a minimal image so we don't ship the entire Go toolchain
FROM alpine:latest

WORKDIR /app
COPY --from=builder /app/server .

EXPOSE 8081
CMD ["./server"]
