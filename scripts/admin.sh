#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
if [ -x bin/myblog-admin ]; then
    exec ./bin/myblog-admin "$@"
fi
exec go run ./services/blog-api/cmd/myblog-admin "$@"
