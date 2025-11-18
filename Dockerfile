FROM golang:1.24-alpine AS builder
ENV GO111MODULE=on
WORKDIR /app
COPY go.mod .
COPY go.sum .
COPY . .
ENV GOOS=linux
RUN go mod download
RUN go build -o test ./cmd/server/main.go

FROM alpine
WORKDIR /app
COPY --from=builder /app/.env /app/.env
COPY --from=builder /app/test /app/test
COPY --from=builder /app/migrations /app/migrations
EXPOSE 8080
RUN chmod +x /app/test
CMD ["./test"]
