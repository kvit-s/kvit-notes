#!/usr/bin/env bash
# Downloads zig, which builds the math library (tools/build-mathlib.sh), for
# this machine's system and processor, checks it against the SHA-256 that
# ziglang.org publishes for it, unpacks it and prints the folder holding the
# zig program, for adding to the PATH:
#
#   tools/fetch-zig.sh DIR                    # unpacks into DIR
#   export PATH="$(tools/fetch-zig.sh DIR):$PATH"
#   tools/fetch-zig.sh DIR >> "$GITHUB_PATH"  # in a GitHub Actions job
#
# The release workflow (.github/workflows/release.yml) uses it on the Linux
# and Mac machines it builds on. A second run with the same DIR reuses what
# the first unpacked.
#
# The version is the one tools/build-mathlib.sh was written with and the
# Flatpak manifest pins (packaging/flatpak/org.kvit.Notes.yaml). The digests
# are those of https://ziglang.org/download/index.json for 0.16.0, read on
# 2026-12-03; change the version and the digests together.
set -euo pipefail

ZIG_VERSION=0.16.0
dir=${1:?usage: tools/fetch-zig.sh DIR}

case "$(uname -s)/$(uname -m)" in
    Linux/x86_64)
        platform=x86_64-linux
        sum=70e49664a74374b48b51e6f3fdfbf437f6395d42509050588bd49abe52ba3d00 ;;
    Darwin/arm64)
        platform=aarch64-macos
        sum=b23d70deaa879b5c2d486ed3316f7eaa53e84acf6fc9cc747de152450d401489 ;;
    Darwin/x86_64)
        platform=x86_64-macos
        sum=0387557ed1877bc6a2e1802c8391953baddba76081876301c522f52977b52ba7 ;;
    *)
        echo "fetch-zig: no zig $ZIG_VERSION download is recorded for $(uname -s)/$(uname -m)" >&2
        exit 1 ;;
esac

name=zig-$platform-$ZIG_VERSION
mkdir -p "$dir"
dir=$(cd "$dir" && pwd)
if [ ! -x "$dir/$name/zig" ]; then
    archive=$dir/$name.tar.xz
    curl -fsSL --retry 3 "https://ziglang.org/download/$ZIG_VERSION/$name.tar.xz" -o "$archive"
    if command -v sha256sum > /dev/null; then
        got=$(sha256sum "$archive" | cut -d' ' -f1)
    else
        got=$(shasum -a 256 "$archive" | cut -d' ' -f1)
    fi
    if [ "$got" != "$sum" ]; then
        rm -f "$archive"
        echo "fetch-zig: $name.tar.xz has SHA-256 $got, expected $sum" >&2
        exit 1
    fi
    tar -xJf "$archive" -C "$dir"
    rm -f "$archive"
fi
echo "fetch-zig: zig $("$dir/$name/zig" version) in $dir/$name" >&2
echo "$dir/$name"
