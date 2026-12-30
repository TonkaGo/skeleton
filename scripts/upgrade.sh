#!/usr/bin/env bash
# Raise TonkaGo to the newest version and update the running site.
# Changes the versions in go.mod and Dockerfile. Needs Docker and Git, but no
# Go. Bricks belong to the project and stay as they are.
set -euo pipefail
cd "$(dirname "$0")/.."

usage="Usage: bash scripts/upgrade.sh [--check | --prepare] [--yes]
  --check    show the new versions, change nothing
  --prepare  change and build the project, but do not touch the running site
  --yes      do not ask"
check=false prepare=false yes=false
for arg in "$@"; do
  case $arg in
    --check) check=true ;;
    --prepare) prepare=true ;;
    --yes|-y) yes=true ;;
    --help|-h) echo "$usage"; exit 0 ;;
    *) echo "$usage" >&2; exit 2 ;;
  esac
done
for tool in docker git; do
  command -v $tool >/dev/null || { echo "Install $tool first." >&2; exit 1; }
done

confirm() {
  $yes && return
  [[ -t 0 ]] || { echo "Add --yes to run without a question." >&2; return 1; }
  local answer
  read -r -p "$1 [y/N] " answer
  [[ $answer == [yY]* ]]
}

# The files change first and go back unless the upgrade succeeds.
saved=$(mktemp -d)
files=()
keep=false
finish() {
  if ! $keep; then
    for file in "${files[@]}"; do cat "$saved/$file" >"$file"; done
  fi
  rm -rf "$saved"
}
trap finish EXIT
save() {
  (umask 077; for file in "$@"; do cat "$file" >"$saved/$file"; done)
  files=("$@")
}

if git rev-parse --git-dir >/dev/null 2>&1; then
  [[ -z $(git status --porcelain -- go.mod go.sum Dockerfile) ]] ||
    { echo "Commit your changes to go.mod, go.sum and Dockerfile first." >&2; exit 1; }
fi
save go.mod go.sum Dockerfile
image=$(sed -nE 's/^FROM .*(golang:[^ ]+).*/\1/p' Dockerfile | sed -n 1p)
[[ -n $image ]] || { echo "The Dockerfile has no golang build stage." >&2; exit 1; }

# versions FILE: the TonkaGo modules that go.mod requires.
versions() {
  sed -nE 's#^(require)?[[:space:]]*github\.com/TonkaGo/([^ ]+) (v[^ ]+).*#\2 \3#p' "$1"
}
modules=$(versions go.mod | sed '/^TonkaGoStudio\/translations /d; s#^\([^ ]*\) .*#github.com/TonkaGo/\1@upgrade#')
[[ -n $modules ]] || { echo "go.mod does not use TonkaGo." >&2; exit 1; }
echo "Looking for new versions ..."
# shellcheck disable=SC2086
docker run --rm -u "$(id -u):$(id -g)" -e HOME=/tmp -e GOTOOLCHAIN=auto -e GOWORK=off -e GOFLAGS=-mod=mod \
  -v "$PWD:/project" -w /project "$image" sh -c 'go get "$@" && go mod tidy' sh $modules >"$saved/log" 2>&1 ||
  { cat "$saved/log" >&2; exit 1; }

core=$(versions go.mod | sed -n 's#^TonkaGoCore ##p')
sed -i -E "s#(ghcr\.io/tonkago/core:)[^ ]+#\1$core#" Dockerfile
# Projects that still build the Studio themselves: Core names the matching
# version through the translations module. Docker builds from the commit.
if grep -q '/TonkaGoStudio\.git#' Dockerfile; then
  studio=$(versions go.mod | sed -n 's#^TonkaGoStudio/translations ##p')
  sha=$(git ls-remote https://github.com/TonkaGo/TonkaGoStudio "refs/tags/$studio" "refs/tags/$studio^{}" |
    sed -n '$s/[[:space:]].*//p')
  [[ $sha =~ ^[0-9a-f]{40}$ ]] || { echo "Studio has no version $studio." >&2; exit 1; }
  sed -i -E "s|(/TonkaGoStudio\.git#)[^ ]+|\1$sha|" Dockerfile
fi
go=$(sed -nE 's/^go ([0-9.]+)$/\1/p' go.mod)
sed -i -E "s/(golang:)[0-9.]+/\1$go/" Dockerfile

if cmp -s go.mod "$saved/go.mod" && cmp -s Dockerfile "$saved/Dockerfile"; then
  echo "This project uses the newest versions."
  exit 0
fi
versions "$saved/go.mod" | sort >"$saved/old"
versions go.mod | sort >"$saved/new"
join -a 2 -e new -o 0,1.2,2.2 "$saved/old" "$saved/new" |
  while read -r name old new; do if [[ $old != "$new" ]]; then echo "  ${name%/translations} $old -> $new"; fi; done
cmp -s Dockerfile "$saved/Dockerfile" || echo "  Dockerfile: matching Core image, Studio and Go"
echo "Changes: https://github.com/TonkaGo/TonkaGoCore/blob/main/CHANGELOG.md"
if $check; then exit 0; fi
if $prepare; then question="Change and build the project now?"; else question="Build, back up and update the site now?"; fi
confirm "$question" || exit 1

# Build before anything else changes. update.sh reuses the result.
docker build .
keep=true
if git rev-parse --git-dir >/dev/null 2>&1; then
  git commit -q -m "Update TonkaGo" -- go.mod go.sum Dockerfile ||
    echo "Commit go.mod, go.sum and Dockerfile yourself." >&2
fi
if $prepare; then
  echo "The project is ready. Run your tests, then deploy it."
  exit 0
fi
bash scripts/update.sh
