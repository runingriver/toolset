PROJECT      := chrome-history-plus
WORKFLOW     := Chrome-History-Plus.alfredworkflow
override GOOS        := darwin
override GOARCH      := arm64
override CGO_ENABLED := 1

.PHONY: all build dist clean verify-arch

all: dist

build:
	rm -rf build
	mkdir -p build
	CGO_ENABLED=$(CGO_ENABLED) GOOS=$(GOOS) GOARCH=$(GOARCH) go build -trimpath -ldflags="-s -w" -o build/$(PROJECT) .
	cp _workflow/* build/

verify-arch: build
	@file build/$(PROJECT) | grep -q "arm64" || (echo "错误：构建产物不是 arm64"; exit 1)

dist: verify-arch
	rm -f $(WORKFLOW)
	(cd build && zip -qr "../$(WORKFLOW)" .)
	@echo "已生成 $(WORKFLOW)"

clean:
	rm -rf build
	rm -f $(WORKFLOW)
