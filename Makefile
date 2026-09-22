TAG := $(shell git describe --tags)
BIN := klo
DIST := dist
GO ?= go
LDFLAGS := -s -w

# GOOS/GOARCH/release name, keeping the naming of the earlier releases.
PLATFORMS := darwin/amd64/x86_64-apple-darwin \
             darwin/arm64/aarch64-apple-darwin \
             linux/amd64/x86_64-unknown-linux-musl \
             linux/arm64/aarch64-unknown-linux-musl

.PHONY: build
build:
	$(GO) build -trimpath -ldflags '$(LDFLAGS)' -o $(BIN) .

.PHONY: test
test:
	$(GO) test ./...

.PHONY: vet
vet:
	$(GO) vet ./...

.PHONY: check
check: vet test

.PHONY: install
install:
	$(GO) install -trimpath -ldflags '$(LDFLAGS)' .

.PHONY: clean
clean:
	rm -rf $(BIN) $(DIST)

.PHONY: release
release: check
	@echo Building release for tag $(TAG)
	rm -rf $(DIST)
	mkdir -p $(DIST)
	@set -e; for platform in $(PLATFORMS); do \
		goos=$${platform%%/*}; rest=$${platform#*/}; \
		goarch=$${rest%%/*}; name=$${rest#*/}; \
		echo "  $$goos/$$goarch -> $$name"; \
		mkdir -p $(DIST)/$$name; \
		CGO_ENABLED=0 GOOS=$$goos GOARCH=$$goarch \
			$(GO) build -trimpath -ldflags '$(LDFLAGS)' -o $(DIST)/$$name/$(BIN) .; \
		tar -czf $(DIST)/kube-locate-$(TAG)-$$name.tar.gz -C $(DIST)/$$name $(BIN); \
		shasum -a 256 $(DIST)/$$name/$(BIN) > $(DIST)/kube-locate-$(TAG)-$$name.sha256; \
		rm -rf $(DIST)/$$name; \
	done
