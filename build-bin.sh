#!/bin/sh
set -eu

if [ "$#" -lt 1 ]; then
    echo "usage: $0 <version>" >&2
    exit 10
fi

version=$1
mkdir -p bin/bin

git_commit=$(git rev-parse HEAD 2>/dev/null || true)
build_date=$(date -u +'%Y-%m-%dT%H:%M:%SZ')
ldflags="-s -w -X github.com/andrewbytecoder/nmq/version.Version=$version"
ldflags="$ldflags -X github.com/andrewbytecoder/nmq/version.gitCommit=$git_commit"
ldflags="$ldflags -X github.com/andrewbytecoder/nmq/version.buildDate=$build_date"

CGO_ENABLED=0 go build -trimpath -tags netgo -ldflags "$ldflags" -o bin/bin/nmq ./cmd/nmq
echo "binary written to bin/bin/nmq"
