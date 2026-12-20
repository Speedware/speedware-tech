#!/usr/bin/env bash
set -euo pipefail

[ $# = 1 ] || { echo "Использование: ./publish.sh root@адрес-сервера" >&2; exit 1; }
cd "$(dirname "${BASH_SOURCE[0]}")"

build=$(mktemp -d)
trap 'rm -rf "$build"' EXIT

echo "Собираю"
[ -d web/node_modules ] || npm --prefix web ci
npm --prefix web run build -- --logLevel warn
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o "$build/speedware" ./cmd/speedware
cp -R web/dist "$build/web"
cp server/* "$build/"
chmod -R a+rX "$build"

echo "Загружаю на $1"
release=/opt/speedware/releases/$(date -u +%Y%m%d-%H%M%S)
COPYFILE_DISABLE=1 tar -C "$build" --exclude .DS_Store -czf - . |
  ssh "$1" "set -e; mkdir -p $release; tar -xzf - --no-same-owner -C $release; chmod 755 $release; bash $release/install.sh"
