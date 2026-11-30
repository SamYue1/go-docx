.PHONY: vet test bdd cover lint check

vet:
	go vet ./...

test:
	go test ./...

bdd:
	go test ./test/features/ -count=1

cover:
	go test ./test/features/ -coverpkg=./... -cover -count=1

lint:
	golangci-lint run ./...

check: vet test bdd lint
