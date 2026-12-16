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

# RPMs must be built in the requested Rocky Linux release, not just named el9.
source /etc/os-release
if [[ $ID != rocky || $VERSION_ID != 9.9 ]]; then
    echo "RPM builds require Rocky Linux 9.9" >&2
    exit 1
fi
case $(uname -m) in
    x86_64|aarch64) ;;
    *) echo "Unsupported RPM architecture" >&2; exit 1 ;;
esac

cd "$(dirname "$0")/.."
mkdir -p "$2"
release_dir=$(cd "$2" && pwd)
release_sha=$(git rev-parse HEAD)
release_date=$(git show -s --format=%cI HEAD)
export SOURCE_DATE_EPOCH=$(git show -s --format=%ct HEAD)
release_work=$(mktemp -d)
trap 'rm -rf "$release_work"' EXIT
mkdir -p "$release_work"/{BUILD,BUILDROOT,RPMS,SOURCES,SPECS,SRPMS}
git archive --format=tar.gz --prefix="ablestack-cloudmonkey-$release_version/" HEAD \
    > "$release_work/SOURCES/ablestack-cloudmonkey-$release_version.tar.gz"

rpmbuild -bb \
    --define "_topdir $release_work" \
    --define "cmk_version $release_version" \
    --define "cmk_git_sha $release_sha" \
    --define "cmk_build_date $release_date" \
    --define 'dist .el9' \
    packaging/ablestack-cloudmonkey.spec

find "$release_work/RPMS" -type f -name '*.rpm' -exec cp -p {} "$release_dir/" \;
rpm -qp --qf '%{NAME} %{VERSION}-%{RELEASE} %{ARCH}\n' "$release_dir/"*.rpm
