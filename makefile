VERSION = none
MESSAGE = Release version $(VERSION)

.PHONY: all ci build wasm tests examples release upload

all: ci

ci: build wasm

build:
	CGO_ENABLED=0 go build ./...

wasm:
	CGO_ENABLED=0 GOOS=js GOARCH=wasm go build ./...

tests:
	mkdir -p bin/tests
	CGO_ENABLED=0 go build -o bin/tests/ ./tests/...

examples:
	mkdir -p bin/examples
	CGO_ENABLED=0 go build -o bin/examples/ ./examples/...

release:
	git add .
	git commit -m "$(MESSAGE)"
	git tag $(VERSION)
	git push origin $(VERSION)
	make upload VERSION=$(VERSION)

upload:
	GOPROXY=proxy.golang.org go list -m vuelto.pp.ua@$(VERSION)
