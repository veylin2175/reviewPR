FROM golang:1.23.6-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o /review-pr ./cmd/review-pr

FROM alpine:3.18

WORKDIR /app

COPY --from=builder /review-pr /app/review-pr

COPY ./config ./config

RUN chmod +x /app/review-pr

EXPOSE 8080

CMD ["/app/review-pr"]