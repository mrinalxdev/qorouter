#!/usr/bin/env bash
# Fetch the gRPC, protobuf and OpenSSL runtimes needed by the C++ client into
# a user-local prefix, so `make cpp` can build cpp/client.cpp without root.
#
# The Arch packages are unpacked (never installed) into
#   ~/.local/share/qorouter/deps/prefix
# and consumed by cpp/CMakeLists.txt through CMAKE_PREFIX_PATH.
set -euo pipefail

MIRROR="${QOROUTER_DEPS_MIRROR:-https://geo.mirror.pkgbuild.com/extra/os/x86_64}"
CORE_MIRROR="${QOROUTER_DEPS_CORE_MIRROR:-https://geo.mirror.pkgbuild.com/core/os/x86_64}"
DEST="${QOROUTER_DEPS:-$HOME/.local/share/qorouter/deps}"
PREFIX="$DEST/prefix"

have_deps() {
  [ -f "$PREFIX/usr/lib/cmake/grpc/gRPCConfig.cmake" ] &&
    [ -f "$PREFIX/usr/lib/cmake/protobuf/protobuf-config.cmake" ] &&
    [ -x "$PREFIX/usr/bin/grpc_cpp_plugin" ] &&
    [ -x "$PREFIX/usr/bin/protoc" ] &&
    [ -e "$PREFIX/usr/lib/libssl.so" ]
}

if have_deps; then
  echo "C++ gRPC/protobuf deps already present in $PREFIX"
  exit 0
fi

# Latest build of a package from a mirror index, e.g. grpc-1.85.4-2.
latest() {
  local base="$1" name="$2" pattern="$3"
  {
    curl -fsSL --max-time 60 "$base/" |
      grep -oE "${name}-[0-9][0-9.A-Za-z_]*-[0-9]+-x86_64\.pkg\.tar\.zst" |
      grep -E "$pattern" |
      sort -u -V |
      tail -n 1
  } || true
}

# Only gRPC 1.x is current; 6.x entries in the index are legacy releases.
GRPC_PKG="$(latest "$MIRROR" grpc '^grpc-1\.')"
PROTOBUF_PKG="$(latest "$MIRROR" protobuf '^protobuf-')"
# gRPC links against the OpenSSL soname shipped by the current repo; fetching
# it keeps the client off the system's older libssl.
OPENSSL_PKG="$(latest "$CORE_MIRROR" openssl '^openssl-')"

if [ -z "$GRPC_PKG" ] || [ -z "$PROTOBUF_PKG" ] || [ -z "$OPENSSL_PKG" ]; then
  echo "error: could not determine package versions from the mirror" >&2
  exit 1
fi

echo "fetching $GRPC_PKG, $PROTOBUF_PKG and $OPENSSL_PKG"

TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

fetch() {
  local base="$1" pkg="$2"
  echo "  downloading $pkg"
  curl -fL --max-time 300 -o "$TMP/$pkg" "$base/$pkg"
}

fetch "$MIRROR" "$GRPC_PKG"
fetch "$MIRROR" "$PROTOBUF_PKG"
fetch "$CORE_MIRROR" "$OPENSSL_PKG"

mkdir -p "$PREFIX"
for pkg in "$GRPC_PKG" "$PROTOBUF_PKG" "$OPENSSL_PKG"; do
  echo "  unpacking $pkg"
  bsdtar -xf "$TMP/$pkg" -C "$PREFIX"
done

if ! have_deps; then
  echo "error: unpacked packages are incomplete in $PREFIX" >&2
  exit 1
fi

printf '%s\n%s\n%s\n' "$GRPC_PKG" "$PROTOBUF_PKG" "$OPENSSL_PKG" >"$DEST/versions"
echo "C++ gRPC/protobuf deps ready in $PREFIX"
