#!/bin/sh
set -eu
script_dir=$(CDPATH= cd "$(dirname "$0")" && pwd)
. "$script_dir/build-common.sh"
script_name=build-c260
arch=${1:-arm64}
check_arch "$arch"
require_upx
prepare_dependencies
case "$arch" in
    arm64) target=aarch64-linux-musl ;;
    amd64) target=x86_64-linux-musl ;;
esac
mkdir -p bin
build="$PWD/bin/c260-build"
mkdir -p "$build"
version=1.6.1
prefix="$build/opus-$version-$arch"
export CC="zig cc -target $target"
if [ ! -f "$prefix/lib/libopus.a" ]; then
    archive="opus-$version.tar.gz"
    (
        cd "$build"
        curl -fsSL "https://downloads.xiph.org/releases/opus/$archive" -o "$archive"
        echo "6ffcb593207be92584df15b32466ed64bbec99109f007c82205f0194572411a1  $archive" | shasum -a 256 -c -
        tar xzf "$archive"
        cd "opus-$version"
        AR='zig ar' RANLIB='zig ranlib' CFLAGS='-O3' ./configure --host="$target" \
            --prefix="$prefix" --disable-shared --enable-static --disable-doc --disable-extra-programs
        make -j4
        make install
    )
fi
export PKG_CONFIG_LIBDIR="$prefix/lib/pkgconfig"
export CGO_ENABLED=1 GOOS=linux GOARCH="$arch"
# Apply the same mDNS pairing fix as pi-cam without changing the module cache.
go mod download github.com/brutella/dnssd
stage=$(mktemp -d "$build/dnssd.XXXXXX")
trap 'rm -rf "$stage"' EXIT
cp -R "$(go list -m -f '{{.Dir}}' github.com/brutella/dnssd)/." "$stage/"
chmod -R u+w "$stage"
patch -s -d "$stage" -p1 -F0 < patches/dnssd-v1.2.14.patch
cp go.mod "$stage/camera.mod"
cp go.sum "$stage/camera.sum"
go mod edit -modfile="$stage/camera.mod" -replace="github.com/brutella/dnssd=$stage"
go build -modfile="$stage/camera.mod" -trimpath -buildvcs=false -tags netgo,osusergo \
    -ldflags='-s -w -buildid= -linkmode external -extldflags "-static -s"' \
    -o "bin/homekit-c260-linux-$arch" ./cmd/homekit-c260
upx --best --lzma -q "bin/homekit-c260-linux-$arch"
