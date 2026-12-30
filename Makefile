TAG := $(shell git describe --tags)
BLOOD_VERSION := $(shell sed -n 's/.*toolchain: "\(.*\)".*/\1/p' package.blood)
BIN := klo
DIST := dist
IMAGE := klo-build:$(BLOOD_VERSION)
MACOS := aarch64-apple-darwin x86_64-apple-darwin
LINUX := aarch64-unknown-linux-musl x86_64-unknown-linux-musl

.PHONY: build
build:
	blood build -o $(BIN)

.PHONY: test
test:
	blood test

.PHONY: check
check: test
	blood check
	blood lint

.PHONY: clean
clean:
	rm -rf $(BIN) $(DIST)

# Needs an Apple silicon Mac with Docker. The x86_64 macOS build fails to assemble without full LTO.
.PHONY: release
release: check
	@echo Building release for tag $(TAG)
	rm -rf $(DIST)
	mkdir -p $(addprefix $(DIST)/,$(MACOS) $(LINUX))
	blood build --target macos-arm64 -o $(DIST)/aarch64-apple-darwin/$(BIN)
	blood build --target macos-x64 --lto full -o $(DIST)/x86_64-apple-darwin/$(BIN)
	docker build -q -t $(IMAGE) --build-arg BLOOD_VERSION=$(BLOOD_VERSION) - < release.Dockerfile
	docker run --rm -v "$(CURDIR)/src:/src/src:ro" -v "$(CURDIR)/package.blood:/src/package.blood:ro" -v "$(CURDIR)/$(DIST):/dist" $(IMAGE) \
		sh -ec 'for t in $(LINUX); do blood build --target $$t -o /dist/$$t/$(BIN); done'
	@set -e; for t in $(MACOS) $(LINUX); do \
		tar -czf $(DIST)/kube-locate-$(TAG)-$$t.tar.gz -C $(DIST)/$$t $(BIN); \
		shasum -a 256 $(DIST)/$$t/$(BIN) > $(DIST)/kube-locate-$(TAG)-$$t.sha256; \
		rm -r $(DIST)/$$t; \
	done
