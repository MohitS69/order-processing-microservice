BINARY_NAME=inventory-service

build:
	go build -o bin/$(BINARY_NAME) .

run: build
	./bin/$(BINARY_NAME)

clean:
	go clean
	rm -f bin/$(BINARY_NAME)
