#!/bin/sh

#./build.sh [output]: go + rust + c in one binary

set -e

cd "$(dirname "$0")"
OUT="${1:-bin/qsh}"
RUST=Source/native/rust

mkdir -p "$(dirname "$OUT")"

build_native() {
	cargo build --release --locked --manifest-path "$RUST/Cargo.toml" --target-dir "$RUST/target" &&
	rm -f "$OUT" && #go can't see if rust changed
	CGO_ENABLED=1 go build -tags native -trimpath -o "$OUT" ./Source
}

if command -v cargo >/dev/null 2>&1 && build_native; then
	exit 0
fi

printf '\033[33mWarn\033[0m: no Rust or C compiler, using only Go.\n'
go build -trimpath -o "$OUT" ./Source
