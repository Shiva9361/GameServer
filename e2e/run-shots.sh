#!/bin/sh
# Builds the server, takes screenshots of every screen and stops the server again: ./run-shots.sh <folder> [games]
set -e
cd "$(dirname "$0")"
folder=$1
shift
mkdir -p "$folder"
binary=$(mktemp)
(cd .. && go build -o "$binary" .)
SERVER_PORT=8198 "$binary" &
server=$!
trap 'kill $server; rm -f "$binary"' EXIT
sleep 0.5
node shots.mjs http://127.0.0.1:8198 "$folder" "$@"
