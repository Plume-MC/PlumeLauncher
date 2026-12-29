APP_NAME := plume-launcher
VERSION := 1.3.0

.PHONY: help deps doctor dev build windows package-windows linux package-linux arch all run package test test-coverage check check-all checksums

.DEFAULT_GOAL := help

help:
	@echo "$(APP_NAME) $(VERSION) (MyGo)"
	@echo "  make deps          Download Go dependencies"
	@echo "  make doctor        Check the MyGo development environment"
	@echo "  make dev           Run the app in MyGo dev mode"
	@echo "  make build         Build the host platform (packaged)"
	@echo "  make windows       Build the Windows portable .exe and NSIS setup"
	@echo "  make package-windows Build Windows setup and portable zip"
	@echo "  make linux         Build Linux packages (.deb/.rpm/PKGBUILD/AppImage + tarball)"
	@echo "  make package-linux Build Linux packages + portable tarball (A-14)"
	@echo "  make arch          Build the Arch Linux package (.pkg.tar.zst)"
	@echo "  make all           Build Linux + Windows portable"
	@echo "  make run           Alias for dev"
	@echo "  make check         Vet + test"
	@echo "  make test-coverage Go coverage (informational)"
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
	go tool mygo build -platform windows/amd64

package-windows: windows
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/package-windows-portable.ps1

linux:
	go tool mygo build -platform linux/amd64 -skip-installer

package-linux: linux
	bash scripts/package-linux.sh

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

checksums:
	@find build \( -path build/tools -o -path build/AppImage-out \) -prune -o -type f \( -name '*.exe' -o -name '*.tar.gz' -o -name '*.deb' -o -name '*.rpm' -o -name '*.pkg.tar.zst' -o -name '*.AppImage' \) -print0 2>/dev/null | sort -z | xargs -0 -r sha256sum > build/SHA256SUMS || { echo "no artifacts found"; exit 1; }
	@test -s build/SHA256SUMS || { echo "no artifacts found"; exit 1; }
	@cat build/SHA256SUMS
