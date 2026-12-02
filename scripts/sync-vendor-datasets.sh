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

sync_blobless_index() {
  repo_slug="$1"
  repo_url="$2"
  branch="${3:-master}"
  target="${VENDOR_DIR}/${repo_slug}"

  mkdir -p "$(dirname "$target")"

  if [ -d "${target}/.git" ]; then
    echo "==> Updating blobless metadata index ${repo_slug} in ${target} (0 PDF blobs fetched)"
    git -c http.version=HTTP/1.1 -C "$target" fetch --depth=1 --filter=blob:none origin "$branch"
    git -C "$target" update-ref HEAD FETCH_HEAD
    rm -f "${target}/.alcor-index.json"
    return 0
  fi

  attempt=1
  while [ "$attempt" -le 3 ]; do
    echo "==> Cloning blobless metadata index ${repo_slug} into ${target} (attempt ${attempt}/3, --filter=blob:none --no-checkout)"
    if [ -d "${target}/.git" ] || [ ! -e "${target}" ]; then
      rm -rf "$target"
      if git -c http.version=HTTP/1.1 clone --depth=1 --single-branch --filter=blob:none --no-checkout "$repo_url" "$target"; then
        return 0
      fi
    else
      # Preserve existing pdfs/ cache folder if target dir already existed without .git
      tmp_git="$(mktemp -d)"
      if git -c http.version=HTTP/1.1 clone --bare --depth=1 --filter=blob:none "$repo_url" "$tmp_git"; then
        mv "$tmp_git" "${target}/.git"
        git -C "$target" config --bool core.bare false
        rm -f "${target}/.alcor-index.json"
        return 0
      fi
      rm -rf "$tmp_git"
    fi
    attempt=$((attempt + 1))
    sleep 2
  done

  echo "Failed to clone metadata index ${repo_url} into ${target} after 3 attempts." >&2
  return 1
}

sync_sparse_repo() {
  repo_slug="$1"
  repo_url="$2"
  branch="$3"
  shift 3
  target="${VENDOR_DIR}/${repo_slug}"

  mkdir -p "$(dirname "$target")"

  if [ -d "${target}/.git" ]; then
    echo "==> Updating sparse vendor clone ${repo_slug} in ${target} ($*)"
    git -C "$target" sparse-checkout set --cone "$@"
    git -c http.version=HTTP/1.1 -C "$target" fetch --depth=1 origin "$branch"
    git -C "$target" checkout -f FETCH_HEAD
    return 0
  fi

  attempt=1
  while [ "$attempt" -le 3 ]; do
    echo "==> Sparse shallow cloning ${repo_slug} into ${target} (attempt ${attempt}/3; paths: $*)"
    rm -rf "$target"
    if git -c http.version=HTTP/1.1 clone --depth=1 --single-branch --filter=blob:none --no-checkout "$repo_url" "$target"; then
      git -C "$target" sparse-checkout init --cone
      git -C "$target" sparse-checkout set "$@"
      git -c http.version=HTTP/1.1 -C "$target" checkout "$branch"
      return 0
    fi
    attempt=$((attempt + 1))
    sleep 2
  done

  echo "Failed to sparse-clone ${repo_url} into ${target} after 3 attempts." >&2
  return 1
}

sync_repo "lilinji/English" "https://github.com/lilinji/English.git"
sync_repo "Badestrand/russian-dictionary" "https://github.com/Badestrand/russian-dictionary.git"
sync_blobless_index "TapXWorld/ChinaTextbook" "https://github.com/TapXWorld/ChinaTextbook.git" "master"
sync_sparse_repo "ZuodaoTech/everyone-can-use-english" "https://github.com/ZuodaoTech/everyone-can-use-english.git" "main" "1000-hours" "book" "new-edition-drafts"

echo "Done. Vendor datasets ready under ${VENDOR_DIR}."
