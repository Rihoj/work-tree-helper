#!/usr/bin/env bash
set -euo pipefail

version="${1:?missing version}"

if [[ -f "symrelease.env" ]]; then
  # shellcheck disable=SC1091
  source "symrelease.env"
fi

release_targets="${RELEASE_TARGETS:-linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64}"
release_binaries="${RELEASE_BINARIES:-wtn-multi=./cmd/wtn-multi wtn-cleanup=./cmd/wtn-cleanup}"
archive_prefix="${RELEASE_ARCHIVE_PREFIX:-work-tree-helper}"

mkdir -p dist
rm -f dist/*.tar.gz

for target in ${release_targets}; do
  goos="${target%/*}"
  goarch="${target#*/}"
  ext=""
  if [[ "${goos}" == "windows" ]]; then
    ext=".exe"
  fi

  stage_dir="$(mktemp -d)"

  for binary in ${release_binaries}; do
    name="${binary%%=*}"
    pkg="${binary#*=}"
    GOOS="${goos}" GOARCH="${goarch}" CGO_ENABLED=0 go build \
      -trimpath \
      -o "${stage_dir}/${name}${ext}" \
      "${pkg}"
  done

  archive="dist/${archive_prefix}_v${version}_${goos}_${goarch}.tar.gz"
  tar -C "${stage_dir}" -czf "${archive}" .

done
