#!/usr/bin/env bash
# Raise TonkaGo to the newest version and update the running site.
# Changes the versions in go.mod and Dockerfile. Needs Docker and Git, but no
# Go. Bricks belong to the project and stay as they are.
set -euo pipefail
cd "$(dirname "$0")/.."

usage="Usage: bash scripts/upgrade.sh [part ...] [--check | --prepare] [--yes]
  part       core, studio or a bundle such as forms; without a part everything
  --check    show the new versions, change nothing
  --prepare  change and build the project, but do not touch the running site
  --yes      do not ask"
check=false prepare=false yes=false
parts=()
for arg in "$@"; do
  case $arg in
    --check) check=true ;;
    --prepare) prepare=true ;;
    --yes|-y) yes=true ;;
    --help|-h) echo "$usage"; exit 0 ;;
    -*) echo "$usage" >&2; exit 2 ;;
    *) parts+=("${arg,,}") ;;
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
# others: the bundles of other authors, by import path.
others() {
  if [[ -f cmd/tonkago/bundles.go ]]; then
    sed -nE 's#^\t[a-z0-9]+ "([^"]+)"$#\1#p' cmd/tonkago/bundles.go | grep -v '^github\.com/TonkaGo/' || true
  fi
}
# version_of MODULE FILE: its version in go.mod.
version_of() {
  awk -v name="$1" '{ for (i = 1; i < NF; i++) if ($i == name) { print $(i + 1); exit } }' "$2"
}
# release: the version behind a Go tag, v1.202612.0 is 2026.12.0. Older tags stay.
release() {
  sed -E 's/\bv1\.(20[0-9]{2})0?([1-9][0-9]?)\.([0-9])/\1.\2.\3/g'
}
# The Studio is recorded through the module with its texts.
module_of() {
  case $1 in
    core) echo TonkaGoCore ;;
    studio) echo TonkaGoStudio/translations ;;
    *) versions go.mod | cut -d' ' -f1 | grep -ixF "TonkaGo$1" ;;
  esac
}
[[ -n $(versions go.mod) ]] || { echo "go.mod does not use TonkaGo." >&2; exit 1; }
modules=()
if [[ ${#parts[@]} == 0 ]]; then
  while read -r name _; do modules+=("github.com/TonkaGo/$name@upgrade"); done < <(versions go.mod)
  while read -r name; do modules+=("$name@upgrade"); done < <(others)
else
  for part in "${parts[@]}"; do
    if name=$(others | grep -ixF "$part"); then modules+=("$name@upgrade"); continue; fi
    name=$(module_of "$part") || { echo "This project has no bundle \"$part\"." >&2; exit 2; }
    modules+=("github.com/TonkaGo/$name@upgrade")
  done
fi
echo "Looking for new versions ..."
docker run --rm -u "$(id -u):$(id -g)" -e HOME=/tmp -e GOTOOLCHAIN=auto -e GOWORK=off -e GOFLAGS=-mod=mod \
  -v "$PWD:/project" -w /project "$image" sh -c 'go get "$@" && go mod tidy' sh "${modules[@]}" >"$saved/log" 2>&1 ||
  { cat "$saved/log" >&2; exit 1; }

core=$(versions go.mod | sed -n 's#^TonkaGoCore ##p')
studio=$(versions go.mod | sed -n 's#^TonkaGoStudio/translations ##p')
sed -i -E "s#(ghcr\.io/tonkago/core:)[^ ]+#\1$(release <<<"$core")#; s#(ghcr\.io/tonkago/studio:)[^ ]+#\1$(release <<<"$studio")#" Dockerfile
# Projects that still build the Studio themselves use its commit.
if grep -q '/TonkaGoStudio\.git#' Dockerfile; then
  sha=$(git ls-remote https://github.com/TonkaGo/TonkaGoStudio "refs/tags/$studio" "refs/tags/$studio^{}" |
    sed -n '$s/[[:space:]].*//p')
  [[ $sha =~ ^[0-9a-f]{40}$ ]] || { echo "Studio has no version $studio." >&2; exit 1; }
  sed -i -E "s|(/TonkaGoStudio\.git#)[^ ]+|\1$sha|" Dockerfile
fi
go=$(sed -nE 's/^go ([0-9.]+)$/\1/p' go.mod)
sed -i -E "s/(golang:)[0-9.]+/\1$go/" Dockerfile

if cmp -s go.mod "$saved/go.mod" && cmp -s Dockerfile "$saved/Dockerfile"; then
  echo "Nothing to update."
  exit 0
fi
versions "$saved/go.mod" | release | sort >"$saved/old"
versions go.mod | release | sort >"$saved/new"
join -a 2 -e new -o 0,1.2,2.2 "$saved/old" "$saved/new" |
  while read -r name old new; do if [[ $old != "$new" ]]; then echo "  ${name%/translations} $old -> $new"; fi; done
while read -r name; do
  # The module can be a folder above the package.
  while [[ $name == */* && -z $(version_of "$name" go.mod) ]]; do name=${name%/*}; done
  old=$(version_of "$name" "$saved/go.mod") new=$(version_of "$name" go.mod)
  if [[ $old != "$new" ]]; then echo "  $name $old -> $new"; fi
done < <(others)
cmp -s Dockerfile "$saved/Dockerfile" || echo "  Dockerfile: matching images"
echo "Changes: https://github.com/TonkaGo/TonkaGoCore/blob/main/CHANGELOG.md"
if $check; then exit 0; fi
if $prepare; then question="Change and build the project now?"; else question="Build, back up and update the site now?"; fi
confirm "$question" || exit 1

# Build before anything else changes. update.sh reuses the result.
docker build --iidfile "$saved/image" .
# The parts name the lowest versions they need of each other.
options=(--rm --network none)
if [[ -f .env ]]; then options+=(--env-file .env); fi
docker run "${options[@]}" "$(cat "$saved/image")" version --check ||
  { echo "These versions do not fit together. Nothing was changed." >&2; exit 1; }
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
