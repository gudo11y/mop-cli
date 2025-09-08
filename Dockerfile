FROM golang:1.22-alpine

WORKDIR /app

COPY . .

RUN go build -o mop main.go

ENTRYPOINT ["./mop"]