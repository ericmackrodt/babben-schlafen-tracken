FROM golang:1.25.2-alpine

RUN apk add --no-cache gcc musl-dev tzdata ca-certificates

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go tool templ generate ./templates/...
RUN CGO_ENABLED=1 go build -o server .

RUN mkdir -p /app/data
VOLUME ["/app/data"]

EXPOSE 8080
CMD ["./server"]
