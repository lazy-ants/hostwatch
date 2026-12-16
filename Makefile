BIN := bin/hostwatch

.PHONY: build test vet smoke docker clean
build:
	go build -o $(BIN) ./cmd/hostwatch
test:
	go test -race ./...
vet:
	go vet ./...
smoke: build
	./scripts/smoke.sh $(BIN)
docker:
	docker build -t hostwatch .
clean:
	rm -rf bin dist
