# shellcheck shell=bash
# Shared by quickstart.sh and upgrade.sh. Source it from the project folder.

# uses_image: true when this installation runs the published image (see README).
uses_image() {
  [[ -f .env ]] && grep -Eq '^COMPOSE_FILE=.*docker-compose\.image\.yml' .env
}

# newest_version REPOSITORY [CURRENT]: the newest release tag. Release
# candidates count only as long as there is no final release. Never older than
# CURRENT.
newest_version() {
  local tags pick
  tags=$(git -c versionsort.suffix=- ls-remote --tags --refs --sort=-version:refname \
    "https://github.com/TonkaGo/$1" 'refs/tags/v*' | sed 's#.*refs/tags/##' |
    grep -E '^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.]+)?$') || return 1
  pick=$(grep -v -e - <<<"$tags" | sed -n 1p) || true
  pick=${pick:-$(sed -n 1p <<<"$tags")}
  if [[ -n ${2:-} ]]; then
    # The list is sorted, newest first: the first of the two wins.
    pick=$(grep -Fx -e "$pick" -e "$2" <<<"$tags" | sed -n 1p)
  fi
  echo "$pick"
}
