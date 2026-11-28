lint:
	go tool golangci-lint run ./...

test:
	go test ./... -cover

tidy:
	go mod tidy

proto:
	go tool buf lint
	go tool buf generate
