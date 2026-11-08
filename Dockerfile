FROM golang:1.25.5-alpine AS builder

WORKDIR /app

COPY go.mod .

RUN go mod download

COPY . .

RUN go build -o bk ./cmd/api/main.go

FROM alpine:3.20

WORKDIR /app

COPY --from=builder /app/bk .

CMD ["./bk"]