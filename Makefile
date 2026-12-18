.DEFAULT_GOAL := verify
.PHONY: build test vet fmt-check vuln verify

VULN_VERSION := v1.11.0

build:
	go build ./...

test:
	go test ./...

vet:
	go vet ./...

fmt-check:
	@files="$$(gofmt -l .)"; if [ -n "$$files" ]; then printf '%s\n' "$$files"; exit 1; fi

vuln:
	go run golang.org/x/vuln/cmd/govulncheck@$(VULN_VERSION) ./...

verify:
	go mod download
	go mod verify
	$(MAKE) fmt-check build vet test vuln
