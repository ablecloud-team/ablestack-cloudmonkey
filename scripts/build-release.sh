#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
set -euo pipefail

if [[ $# != 2 ]]; then
    echo "Usage: $0 VERSION OUTPUT_DIRECTORY" >&2
    exit 1
fi
release_version=${1#v}
if [[ ! $release_version =~ ^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
    echo "VERSION must be MAJOR.MINOR.PATCH, optionally prefixed with v" >&2
    exit 1
fi

cd "$(dirname "$0")/.."
mkdir -p "$2"
release_dir=$(cd "$2" && pwd)
release_sha=$(git rev-parse HEAD)
release_date=$(git show -s --format=%cI HEAD)
release_work=$(mktemp -d)
trap 'rm -rf "$release_work"' EXIT
release_ldflags="-s -w -X github.com/apache/cloudstack-cloudmonkey/config.BuildVersion=$release_version -X main.GitSHA=$release_sha -X main.BuildDate=$release_date"

for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64; do
    target_os=${target%/*}
    target_arch=${target#*/}
    archive_name="ablestack-cloudmonkey-$release_version-$target_os-$target_arch"
    archive_dir="$release_work/$archive_name"
    mkdir -p "$archive_dir"
    binary=cmk
    if [[ $target_os == windows ]]; then
        binary=cmk.exe
    fi
    CGO_ENABLED=0 GOOS=$target_os GOARCH=$target_arch go build -mod=vendor -trimpath -buildvcs=false \
        -ldflags "$release_ldflags" -o "$archive_dir/$binary" .
    cp LICENSE README.md MOLD_COMPATIBILITY.md RELEASE.md "$archive_dir/"
    if [[ $target_os == windows ]]; then
        (cd "$release_work" && zip -qr "$release_dir/$archive_name.zip" "$archive_name")
    else
        tar -czf "$release_dir/$archive_name.tar.gz" -C "$release_work" "$archive_name"
    fi
done

git archive --format=tar.gz --prefix="ablestack-cloudmonkey-$release_version-src/" HEAD \
    > "$release_dir/ablestack-cloudmonkey-$release_version-src.tar.gz"
