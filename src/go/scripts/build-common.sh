#!/bin/sh

module_root=$(CDPATH= cd "$(dirname "$script_dir")" && pwd)
cd "$module_root"

prepare_dependencies() {
    ./scripts/prepare-hap.sh
    ./scripts/prepare-atvremote.sh
}

require_upx() {
    command -v upx >/dev/null 2>&1 || {
        echo "$script_name: upx is required" >&2
        exit 1
    }
}

check_arch() {
    case "$1" in
        amd64|arm64) ;;
        *)
            echo "$script_name: unsupported architecture: $1" >&2
            exit 1
            ;;
    esac
}

build_go() {
    name=$1
    arch=$2
    package=$3
    GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build \
        -trimpath -buildvcs=false -tags netgo,osusergo \
        -ldflags='-s -w -buildid=' \
        -o "bin/$name-linux-$arch" "$package"
    upx --best --lzma -q "bin/$name-linux-$arch"
}
