#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
go test -race -tags nomsgpack ./internal/{appdata,archive,download,fsops,host,java,launcher,minecraft,minecraft/mcladapter,pack,processutil,repoapi,repository,selfupdate,settings} ./cmd/{repository,release-sign,hostctl}
for dir in cmd/launcher/frontend cmd/host/frontend; do
  (cd "$dir"; npm ci; npm run build; touch dist/.gitkeep)
done
