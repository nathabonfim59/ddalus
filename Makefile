# ddalus build, test and packaging.
#   make            build both binaries into build/
#   make test       unit tests with the race detector
#   make shots      headless screenshots into docs/screenshots
#   make packages   .pkg.tar.zst, .deb and .rpm into dist/ (nfpm)
#   make appimage   dist/ddalus-$(VERSION)-x86_64.AppImage

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null | sed 's/^v//' | grep -E '^[0-9]' || echo 0.1.0)
ARCH    ?= amd64
LDFLAGS := -s -w -X github.com/nathabonfim59/ddalus/internal/ui.Version=$(VERSION)
GOFLAGS := -trimpath
NFPM    := build/nfpm

.PHONY: all build test shots packages arch deb rpm appimage clean

all: build

build:
	mkdir -p build
	go build $(GOFLAGS) -ldflags '$(LDFLAGS)' -o build/ddalus ./cmd/ddalus
	CGO_ENABLED=0 go build $(GOFLAGS) -ldflags '-s -w' -o build/ddalus-helper ./cmd/ddalus-helper

test:
	go vet ./...
	go test -race -count=1 ./...

# Where it works / SSH & Security show the build machine's real configuration,
# so only the simulated-sensor screens are kept in docs/.
shots:
	go run ./cmd/ddalus-shots -out docs/screenshots
	rm -f docs/screenshots/06-unlock.png docs/screenshots/07-ssh.png

packages: arch deb rpm

# nfpm is pinned in tools/go.mod (checksums in tools/go.sum).
$(NFPM): tools/go.mod tools/go.sum
	mkdir -p build
	go -C tools build -trimpath -o ../$(NFPM) github.com/goreleaser/nfpm/v2/cmd/nfpm

arch deb rpm: build $(NFPM)
	mkdir -p dist
	VERSION=$(VERSION) ARCH=$(ARCH) $(NFPM) package --config packaging/nfpm.yaml \
		--packager $(if $(filter arch,$@),archlinux,$@) --target dist/

appimage: build
	VERSION=$(VERSION) ./packaging/appimage/build.sh

clean:
	rm -rf build dist
