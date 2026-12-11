#!/usr/bin/env bash
set -euo pipefail

chart_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
values_file="$chart_dir/values.yaml"
image_repository=$(sed -n "s/^    repository: \([^[:space:]]*\)$/\1/p" "$values_file" | head -n 1)
image_tag=$(sed -n "s/^    tag: '\([^']*\)'$/\1/p" "$values_file" | head -n 1)
image_ref=${1:-"$image_repository:$image_tag"}
if [[ -z "$image_repository" || -z "$image_tag" ]]; then
  echo "Could not determine CyberChef image from $values_file" >&2
  exit 1
fi
tmp_dir=$(mktemp -d)
container_id=''

cleanup() {
  if [[ -n "$container_id" ]]; then
    docker rm "$container_id" >/dev/null
  fi
  rm -rf "$tmp_dir"
}
trap cleanup EXIT

docker pull --quiet "$image_ref" >/dev/null
container_id=$(docker create "$image_ref")
docker cp "$container_id:/usr/share/nginx/html/index.html" "$tmp_dir/index.html" >/dev/null

inline_script_hash=$(
  perl -0ne 'while (/<script\b(?![^>]*\bsrc\s*=)[^>]*>(.*?)<\/script>/sig) { print $1 }' "$tmp_dir/index.html" \
    | openssl dgst -sha256 -binary \
    | base64 | tr -d '\n'
)

if [[ -z "$inline_script_hash" ]]; then
  echo 'No inline script found in CyberChef index.html' >&2
  exit 1
fi

new_hash="sha256-$inline_script_hash"
sed -i.bak -E "s#(inlineScriptHash: ')[^']*(')#\1$new_hash\2#" "$values_file"
rm -f "$values_file.bak"
echo "Updated CyberChef CSP hash to $new_hash"
