#!/usr/bin/env bash
# ./build.sh [variant...]      variants: tcp grpc xhttp, default all
# TARGETS="mipsle arm64" ./build.sh grpc
# UPX=0 ./build.sh             skip packing
set -euo pipefail
cd "$(dirname "$0")"

RELEASE=${RELEASE:-dev}
TARGETS=${TARGETS:-"mipsle mips armv5 armv7 arm64 amd64"}
COMMIT=$(git rev-parse --short=7 HEAD)
[ $# -gt 0 ] || set -- tcp grpc xhttp

export GOOS=linux CGO_ENABLED=0
mkdir -p dist

for target in $TARGETS; do
	unset GOARM GOMIPS
	case $target in
	mipsle | mips) export GOARCH=$target GOMIPS=softfloat ;;
	armv5) export GOARCH=arm GOARM=5 ;;
	armv7) export GOARCH=arm GOARM=7 ;;
	arm64 | amd64) export GOARCH=$target ;;
	*) echo "unknown target: $target" >&2; exit 2 ;;
	esac
	for variant in "$@"; do
		case $variant in
		tcp) tags=raskur ;;
		grpc) tags=raskur,raskur_grpc,grpcnotrace ;;
		xhttp) tags=raskur,raskur_xhttp ;;
		*) echo "unknown variant: $variant" >&2; exit 2 ;;
		esac
		out=dist/raskur-core-$variant-$target
		go build -trimpath -buildvcs=false -tags "$tags" \
			-ldflags "-s -w -X github.com/xtls/xray-core/core.build=$COMMIT -X github.com/xtls/xray-core/core.raskurRelease=$RELEASE" \
			-o "$out" ./main
		raw=$(wc -c <"$out")
		[ "${UPX:-1}" = 0 ] || upx --best --lzma -qqq "$out"
		printf '%-28s %9d -> %8d\n' "${out#dist/}" "$raw" "$(wc -c <"$out")"
	done
done
