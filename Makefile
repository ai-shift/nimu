.PHONY: install test vet

install:
	go install honnef.co/go/tools/cmd/staticcheck@latest

test:
	go test -v ./...

vet:
	go vet ./...
	staticcheck ./...
