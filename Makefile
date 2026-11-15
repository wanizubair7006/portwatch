build:
	go build -o portwatch .

test:
	go test ./...

.PHONY: build test
