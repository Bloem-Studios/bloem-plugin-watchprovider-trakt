# bloem-plugin-sdk is private. Versions proxy.golang.org cached while it was public still come from the proxy; newer
# ones come straight from GitHub with your git credentials (gh auth login) and skip sum.golang.org, which cannot read
# them. go.sum still pins every module's hash.
export GONOSUMDB ?= github.com/Bloem-Studios/*
.PHONY: test verify build release release-check source-archive
VERSION ?= 0.3.0
RELEASE_PLATFORMS ?= linux/amd64 linux/arm64 darwin/arm64
RELEASE_DIR ?= bin/release-$(VERSION)

build:
	mkdir -p bin
	GOWORK=off go build -trimpath -ldflags '-X main.version=$(VERSION)' -o bin/plugin .

test:
	GOWORK=off go test -count=1 ./...

verify:
	test -z "$$(gofmt -l .)"
	GOWORK=off go test -race -count=1 ./...
	GOWORK=off go vet ./...
	$(MAKE) build
	./bin/plugin manifest > bin/manifest.json
	python3 scripts/check-manifest.py bin/manifest.json

# Reproducible catalog binaries: stripped, no build ID, version stamped. Each
# platform also gets the manifest the server installs for it, generated from
# the binary, a server archive (manifest.json + plugin) and catalog-entry.json.
# Publish through the catalog; never hand-write a manifest or an archive.
release:
	mkdir -p $(RELEASE_DIR)
	for platform in $(RELEASE_PLATFORMS); do \
		os=$${platform%/*}; arch=$${platform#*/}; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch GOWORK=off go build -trimpath -ldflags '-s -w -buildid= -X main.version=$(VERSION)' -o $(RELEASE_DIR)/plugin-$$os-$$arch . || exit 1; \
	done
	cd $(RELEASE_DIR) && sha256sum plugin-* > checksums.txt
	GOWORK=off go run ./scripts/releasecheck -package -dir $(RELEASE_DIR) -version $(VERSION) -platforms "$(RELEASE_PLATFORMS)"

# Fails when a manifest, archive, checksum, platform list or version disagrees
# with the binaries. CATALOG=<bloem-plugins manifest.json> also checks the
# catalog entry.
release-check:
	GOWORK=off go run ./scripts/releasecheck -dir $(RELEASE_DIR) -version $(VERSION) -platforms "$(RELEASE_PLATFORMS)" $(if $(CATALOG),-catalog $(CATALOG))

# The Corresponding Source each release carries (AGPL-3.0 section 6): the
# committed tree at HEAD.
source-archive:
	mkdir -p $(RELEASE_DIR)
	git archive --format=tar.gz --prefix=bloem-plugin-watchprovider-trakt-$(VERSION)/ -o $(RELEASE_DIR)/bloem-plugin-watchprovider-trakt-$(VERSION)-source.tar.gz HEAD
