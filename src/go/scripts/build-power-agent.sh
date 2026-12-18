#!/bin/sh
set -eu
script_dir=$(CDPATH= cd "$(dirname "$0")" && pwd)
. "$script_dir/build-common.sh"
script_name=build-power-agent
arch=${1:-amd64}
check_arch "$arch"
require_upx
prepare_dependencies
mkdir -p bin
build_go power-agent "$arch" ./cmd/power-agent
