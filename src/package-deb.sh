#!/bin/sh
set -eu

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
VERSION=0.6.2
DPKG_ARCH=$(dpkg --print-architecture)
GOARM=
case "$DPKG_ARCH" in
  amd64) GOARCH=amd64 ;;
  arm64) GOARCH=arm64 ;;
  armhf) GOARCH=arm; GOARM=7 ;;
  armel) GOARCH=arm; GOARM=5 ;;
  i386) GOARCH=386 ;;
  ppc64el) GOARCH=ppc64le ;;
  ppc64) GOARCH=ppc64 ;;
  s390x) GOARCH=s390x ;;
  riscv64) GOARCH=riscv64 ;;
  loong64) GOARCH=loong64 ;;
  mipsel) GOARCH=mipsle ;;
  mips64el) GOARCH=mips64le ;;
  *) echo "Unsupported Debian architecture: $DPKG_ARCH" >&2; exit 1 ;;
esac
STAGE=$(mktemp -d "${TMPDIR:-/tmp}/aqua-pm.XXXXXX")
PKG="$STAGE/pkgroot"
OUT="${ROOT}/aqua-pm_${VERSION}_${DPKG_ARCH}.deb"
trap 'rm -rf "$STAGE"' EXIT HUP INT TERM

cd "$ROOT"
go test ./...
go vet ./...
if [ -n "$GOARM" ]; then export GOARM; fi
CGO_ENABLED=0 GOOS=linux GOARCH="$GOARCH" go build -buildvcs=false -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o aqua .
mkdir -p "$PKG/DEBIAN" "$PKG/usr/bin" "$PKG/usr/share/doc/aqua-pm" \
  "$PKG/usr/share/man/man1" "$PKG/usr/share/bash-completion/completions" \
  "$PKG/usr/share/zsh/vendor-completions" "$PKG/usr/share/fish/vendor_completions.d"
chmod 0755 "$PKG/DEBIAN"
install -m 0755 aqua "$PKG/usr/bin/aqua"
install -m 0644 README.md "$PKG/usr/share/doc/aqua-pm/README.md"
install -m 0644 debian/copyright "$PKG/usr/share/doc/aqua-pm/copyright"
install -m 0644 CHANGELOG.md "$PKG/usr/share/doc/aqua-pm/changelog"
install -m 0644 SECURITY.md "$PKG/usr/share/doc/aqua-pm/SECURITY.md"
install -m 0644 completions/aqua.bash "$PKG/usr/share/bash-completion/completions/aqua"
install -m 0644 completions/_aqua "$PKG/usr/share/zsh/vendor-completions/_aqua"
install -m 0644 completions/aqua.fish "$PKG/usr/share/fish/vendor_completions.d/aqua.fish"
gzip -n -9 -c man/aqua.1 > "$PKG/usr/share/man/man1/aqua.1.gz"
cat > "$PKG/DEBIAN/control" <<CONTROL
Package: aqua-pm
Version: ${VERSION}
Section: admin
Priority: optional
Architecture: ${DPKG_ARCH}
Depends: apt, dpkg
Maintainer: IrahaX
Description: Secure, themed frontend for Debian package management
 Aqua provides a polished package-management interface while retaining
 native APT repository authentication, dependency resolution, and dpkg state.
CONTROL
rm -f "$OUT"
dpkg-deb --build --root-owner-group "$PKG" "$OUT"
printf '\nBuilt package: %s\n' "$OUT"
