SRC := ./cmd/mdtoc
OUT := ./bin/mdtoc

.PHONY: build fmt check clean

build:
	go build -o ${OUT} ${SRC}

fmt:
	goimports -w .

check:
	@if command -v gocheck >/dev/null 2>&1; then \
		gocheck; \
	else \
		go mod tidy && \
		golangci-lint fmt && \
		golangci-lint run --fix=false && \
		go test ./...; \
	fi

ci:
	@if command -v gocheck >/dev/null 2>&1; then \
		gocheck -mode=ci; \
	else \
		go mod tidy -diff && \
		golangci-lint fmt --diff && \
		golangci-lint run --fix=false && \
		go test -race -shuffle=on ./...; \
	fi

clean:
	rm -f ${OUT}
