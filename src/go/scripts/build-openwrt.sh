#!/bin/sh
set -eu
script_dir=$(CDPATH= cd "$(dirname "$0")" && pwd)
. "$script_dir/build-common.sh"
script_name=build-openwrt
arch=${1:-arm64}
check_arch "$arch"
require_upx
prepare_dependencies
mkdir -p bin
for name in homekit-wol homekit-temperature homekit-chromecast; do
    build_go "$name" "$arch" "./cmd/$name"
done
