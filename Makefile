SRC := ./cmd/mdtoc
OUT := ./bin/mdtoc

build:
	go build -o ${OUT} ${SRC}

fmt:
	goimports -w .

# vet included in .golangci.yml
lint:
	golangci-lint fmt --diff
	golangci-lint run

test:
	go test -race ./...

check: lint test

clean:
	rm -f ${OUT}

re: clean build

.PHONY: build fmt lint test check clean re
