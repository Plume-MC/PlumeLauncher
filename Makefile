APP_NAME := plume-launcher
VERSION := 1.2.0

.PHONY: help deps doctor dev build windows linux arch all run package test test-coverage check check-all appimage checksums

.DEFAULT_GOAL := help

help:
	@echo "$(APP_NAME) $(VERSION) (MyGo)"
	@echo "  make deps          Download Go dependencies"
	@echo "  make doctor        Check the MyGo development environment"
	@echo "  make dev           Run the app in MyGo dev mode"
	@echo "  make build         Build the host platform (packaged)"
	@echo "  make windows       Cross-build the Windows portable .exe (from Linux too)"
	@echo "  make linux         Build Linux packages (.deb/.rpm/PKGBUILD + tarball)"
	@echo "  make arch          Build the Arch Linux package (.pkg.tar.zst)"
	@echo "  make all           Build Linux + Windows portable"
	@echo "  make run           Alias for dev"
	@echo "  make check         Vet + test"
	@echo "  make test-coverage Go coverage (informational)"
	@echo "  make appimage      Wrap the Linux build as an AppImage"
	@echo "  make checksums     Write build/SHA256SUMS for built artifacts"

deps:
	go mod download

doctor:
	go tool mygo doctor

dev:
	go tool mygo dev

build:
	go tool mygo build -skip-installer

windows:
	go tool mygo build -platform windows/amd64 -skip-installer

linux:
	go tool mygo build -platform linux/amd64 -skip-installer

arch: linux
	cd build/linux-amd64 && makepkg --noconfirm --skipinteg -f

all:
	go tool mygo build -platform linux/amd64,windows/amd64 -skip-installer

run: dev

package: build

test:
	go test ./...

test-coverage:
	go test -coverprofile=coverage.out -covermode=atomic ./...
	@total=$$(go tool cover -func=coverage.out | awk '/^total:/ {gsub("%","",$$3); print $$3}'); \
	echo "Go line coverage: $${total}% (informational, no gate)"

check:
	go vet ./...
	go test ./...

check-all: check test-coverage

appimage:
	bash scripts/build-appimage.sh

checksums:
	@find build -type f \( -name '*.exe' -o -name '*.tar.gz' -o -name '*.deb' -o -name '*.rpm' -o -name '*.pkg.tar.zst' \) -print0 2>/dev/null | sort -z | xargs -0 -r sha256sum > build/SHA256SUMS || { echo "no artifacts found"; exit 1; }
	@if [ -d bin ]; then find bin -type f -name '*.AppImage' -print0 | sort -z | xargs -0 -r sha256sum >> build/SHA256SUMS || true; fi
	@test -s build/SHA256SUMS || { echo "no artifacts found"; exit 1; }
	@cat build/SHA256SUMS
