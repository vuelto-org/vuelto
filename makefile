VERSION = none
MESSAGE = Release version $(VERSION)
HOST_GOOS := $(shell go env GOOS)

ifneq ($(filter $(HOST_GOOS),linux freebsd),)
BACKEND_BUILDS = build-x11 build-wayland
endif

.PHONY: all ci build build-x11 build-wayland wasm tests examples release upload

all: ci

ci: build wasm $(BACKEND_BUILDS)

build:
	CGO_ENABLED=0 go build ./...

wasm:
	CGO_ENABLED=0 GOOS=js GOARCH=wasm go build ./...

ifeq ($(filter $(HOST_GOOS),linux freebsd),)
build-x11 build-wayland:
	@echo "Skipping $@; tagged backends are only built on Linux and FreeBSD (host: $(HOST_GOOS))"
else
build-x11:
	CGO_ENABLED=0 go build -tags=x11 ./...

build-wayland:
	CGO_ENABLED=0 go build -tags=wayland ./...
endif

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
