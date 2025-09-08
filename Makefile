BINARY_NAME=mop

all: build

build:
	go build -o $(BINARY_NAME) main.go

run:
	go run main.go

test:
	go test ./...

fmt:
	go fmt ./...

clean:
	rm -f $(BINARY_NAME)