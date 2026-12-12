#!/bin/sh
set -eu

if [ "$#" -lt 1 ]; then
    echo "usage: $0 <version>" >&2
    exit 10
fi

version=$1
git_branch=$(git rev-parse --abbrev-ref HEAD 2>/dev/null || true)
git_tag=$(git describe --tags --abbrev=0 2>/dev/null || true)
git_commit=$(git rev-parse HEAD 2>/dev/null || true)
build_date=$(date -u +'%Y-%m-%dT%H:%M:%SZ')
tree_state=clean
if [ -n "$(git status --porcelain 2>/dev/null || true)" ]; then
    tree_state=dirty
fi

ldflags="-s -w"
ldflags="$ldflags -X github.com/andrewbytecoder/nmq/version.Version=$version"
ldflags="$ldflags -X github.com/andrewbytecoder/nmq/version.gitBranch=$git_branch"
ldflags="$ldflags -X github.com/andrewbytecoder/nmq/version.gitTag=$git_tag"
ldflags="$ldflags -X github.com/andrewbytecoder/nmq/version.gitCommit=$git_commit"
ldflags="$ldflags -X github.com/andrewbytecoder/nmq/version.gitTreeState=$tree_state"
ldflags="$ldflags -X github.com/andrewbytecoder/nmq/version.buildDate=$build_date"

mkdir -p bin
echo "building nmq $version"
CGO_ENABLED=0 go build -trimpath -tags netgo -ldflags "$ldflags" -o bin/nmq ./cmd/nmq

if command -v docker >/dev/null 2>&1; then
    docker build --build-arg NMQ_VERSION="$version" -t "nmq:$version" .
fi
