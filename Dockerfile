FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o todo-api main.go

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/todo-api .

EXPOSE 8080

ENV STORAGE_TYPE=postgres
ENV DATABASE_URL=postgres://todouser:todopass@postgres:5432/todolist?sslmode=disable

CMD ["./todo-api"]
