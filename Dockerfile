# Use a Go image that supports 1.24
FROM golang:1.24-alpine

WORKDIR /app

COPY go.mod ./
COPY go.sum ./

RUN go mod download

COPY . .

EXPOSE 4000

CMD ["go", "run", "main.go"]
