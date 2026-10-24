FROM golang:1.27-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o server .

FROM alpine:3.24
WORKDIR /app

RUN adduser -D -u 10001 app
COPY --from=builder /app/server .
USER app

EXPOSE 8080
CMD ["./server"]