#!/usr/bin/env bash
# Renames this service to your own module path: go.mod, every import and the README titles.
# The service name in logs, traces and the Docker tag is the last part of the path.
#
#   scripts/rename.sh github.com/acme/order-service
set -euo pipefail

NEW=${1:-}
if [[ ! $NEW =~ ^[a-z0-9.-]+\.[a-z]+(/[A-Za-z0-9._~-]+)+$ ]]; then
	echo "usage: $0 <module path>, e.g. github.com/acme/order-service" >&2
	exit 1
fi
cd "$(dirname "$0")/.."

OLD=$(awk '/^module /{print $2}' go.mod)
if [[ $OLD == "$NEW" ]]; then
	echo "module is already $NEW"
	exit 0
fi

go mod edit -module "$NEW"
# only quoted import paths that start with the old module path
find . -name '*.go' -not -path './.git/*' -print0 |
	OLD=$OLD NEW=$NEW xargs -0 perl -pi -e 's{"\Q$ENV{OLD}\E(?=[/"])}{"$ENV{NEW}}g'
NAME=${NEW##*/} perl -pi -e 's{^# .*}{# $ENV{NAME}} if $. == 1; close ARGV if eof' README.md README.id.md
gofmt -w .
go build ./...

echo "renamed $OLD -> $NEW"
