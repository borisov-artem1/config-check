.PHONY: generate test vet lint

generate:
	buf generate

test: generate
	go test ./...

vet:
	go vet ./...

lint:
	buf lint