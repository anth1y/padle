#!/usr/bin/env bash
#
# Build all release binaries and images to directory ./release.
# Run from repository root.
#
set -e

VERSION=$1
if [ -z "${VERSION}" ]; then
	echo "Usage: ${0} VERSION" >> /dev/stderr
	exit 255
fi

if ! command -v docker >/dev/null; then
    echo "cannot find docker"
    exit 1
fi

FLOCK_ROOT=$(dirname "${BASH_SOURCE}")/..

# build-aci is located in the top src directory until v0.13.0,
# while it's under ./scripts/ since v0.1.0.

pushd ${FLOCK_ROOT} >/dev/null
	echo Building flock binaries...
	./scripts/build-binary ${VERSION}
	echo Building container image...
	BINARYDIR=release/flock-${VERSION}-linux-amd64 BUILDDIR=release ./scripts/build-container ${VERSION}
popd >/dev/null
