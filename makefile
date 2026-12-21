VERSION = none
MESSAGE = Release version $(VERSION)
GO_BUILD_FLAGS = -gcflags="github.com/ebitengine/purego/internal/fakecgo=-std"
HOST_GOOS := $(shell go env GOOS)

ifneq ($(filter $(HOST_GOOS),linux freebsd),)
BACKEND_BUILDS = build-x11 build-wayland
endif

.PHONY: all ci build build-x11 build-wayland wasm demo-wasm tests examples format release upload

all: ci

ci: build wasm $(BACKEND_BUILDS)

build:
	CGO_ENABLED=0 go build $(GO_BUILD_FLAGS) ./...

wasm:
	CGO_ENABLED=0 GOOS=js GOARCH=wasm go build $(GO_BUILD_FLAGS) ./...

demo-wasm:
	@set -eu; \
	tmp_dir=$$(mktemp -d website/demo/.wasm.XXXXXX); \
	trap 'rm -rf "$$tmp_dir"' EXIT; \
	for demo in shapes images web fonts basic-window events pixelmap vectors window; do mkdir -p "$$tmp_dir/$$demo"; done; \
	CGO_ENABLED=0 GOOS=js GOARCH=wasm go build $(GO_BUILD_FLAGS) -o "$$tmp_dir/shapes/main.wasm" ./examples/shapes; \
	CGO_ENABLED=0 GOOS=js GOARCH=wasm go build $(GO_BUILD_FLAGS) -o "$$tmp_dir/images/main.wasm" ./examples/images; \
	CGO_ENABLED=0 GOOS=js GOARCH=wasm go build $(GO_BUILD_FLAGS) -o "$$tmp_dir/web/main.wasm" ./examples/web; \
	CGO_ENABLED=0 GOOS=js GOARCH=wasm go build $(GO_BUILD_FLAGS) -o "$$tmp_dir/fonts/main.wasm" ./examples/fonts; \
	CGO_ENABLED=0 GOOS=js GOARCH=wasm go build $(GO_BUILD_FLAGS) -o "$$tmp_dir/basic-window/main.wasm" ./examples/basic-window; \
	CGO_ENABLED=0 GOOS=js GOARCH=wasm go build $(GO_BUILD_FLAGS) -o "$$tmp_dir/events/main.wasm" ./examples/events; \
	CGO_ENABLED=0 GOOS=js GOARCH=wasm go build $(GO_BUILD_FLAGS) -o "$$tmp_dir/pixelmap/main.wasm" ./examples/pixelmap; \
	CGO_ENABLED=0 GOOS=js GOARCH=wasm go build $(GO_BUILD_FLAGS) -o "$$tmp_dir/vectors/main.wasm" ./examples/vectors; \
	CGO_ENABLED=0 GOOS=js GOARCH=wasm go build $(GO_BUILD_FLAGS) -o "$$tmp_dir/window/main.wasm" ./examples/window; \
	for demo in shapes images web fonts basic-window events pixelmap vectors window; do mv "$$tmp_dir/$$demo/main.wasm" "website/demo/$$demo/main.wasm"; done

ifeq ($(filter $(HOST_GOOS),linux freebsd),)
build-x11 build-wayland:
	@echo "Skipping $@; tagged backends are only built on Linux and FreeBSD (host: $(HOST_GOOS))"
else
build-x11:
	CGO_ENABLED=0 go build $(GO_BUILD_FLAGS) -tags=x11 ./...

build-wayland:
	CGO_ENABLED=0 go build $(GO_BUILD_FLAGS) -tags=wayland ./...
endif

tests:
	mkdir -p bin/tests
	CGO_ENABLED=0 go build $(GO_BUILD_FLAGS) -o bin/tests/ ./tests/...

examples:
	mkdir -p bin/examples
	CGO_ENABLED=0 go build $(GO_BUILD_FLAGS) -o bin/examples/ ./examples/...

format:
	@find . -type f -name '*.go' -not -path './.git/*' -print0 | xargs -0 -r gofmt -l | while IFS= read -r file; do gofmt -w "$$file" && printf '%s\n' "$$file"; done

release:
	git add .
	git commit -m "$(MESSAGE)"
	git tag $(VERSION)
	git push origin $(VERSION)
	make upload VERSION=$(VERSION)

upload:
	GOPROXY=proxy.golang.org go list -m vuelto.pp.ua@$(VERSION)
