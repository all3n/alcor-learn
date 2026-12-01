#!/bin/sh
set -eu

VENDOR_DIR="${VENDOR_DIR:-data/vendor}"

sync_repo() {
  repo_slug="$1"
  repo_url="$2"
  target="${VENDOR_DIR}/${repo_slug}"

  mkdir -p "$(dirname "$target")"

  if [ -d "${target}/.git" ]; then
    echo "==> Updating shallow clone ${repo_slug} in ${target}"
    git -c http.version=HTTP/1.1 -C "$target" fetch --depth=1 origin
    git -C "$target" merge --ff-only FETCH_HEAD
    return 0
  fi

  attempt=1
  while [ "$attempt" -le 3 ]; do
    echo "==> Shallow cloning ${repo_slug} into ${target} (attempt ${attempt}/3)"
    rm -rf "$target"
    if git -c http.version=HTTP/1.1 clone --depth=1 --single-branch "$repo_url" "$target"; then
      return 0
    fi
    attempt=$((attempt + 1))
    sleep 2
  done

  echo "Failed to clone ${repo_url} into ${target} after 3 attempts." >&2
  return 1
}

sync_repo "lilinji/English" "https://github.com/lilinji/English.git"
sync_repo "Badestrand/russian-dictionary" "https://github.com/Badestrand/russian-dictionary.git"

echo "Done. Vendor datasets ready under ${VENDOR_DIR}."
