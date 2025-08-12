FROM golang:1.24-alpine

WORKDIR /app
COPY go.* .

RUN go mod download
RUN go mod tidy

COPY . .

RUN go build -o user-segments-service ./internal/server/server.go

CMD ["./user-segments-service"]