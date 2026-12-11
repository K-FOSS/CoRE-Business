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
container_cli=${CONTAINER_CLI:-podman}

if ! command -v "$container_cli" >/dev/null; then
  echo "Container runtime not found: $container_cli" >&2
  exit 1
fi

cleanup() {
  if [[ -n "$container_id" ]]; then
    "$container_cli" rm "$container_id" >/dev/null
  fi
  rm -rf "$tmp_dir"
}
trap cleanup EXIT

"$container_cli" pull --quiet "$image_ref" >/dev/null
container_id=$("$container_cli" create "$image_ref")
"$container_cli" cp "$container_id:/usr/share/nginx/html/index.html" "$tmp_dir/index.html" >/dev/null

mapfile -d '' -t inline_scripts < <(
  perl -0ne 'while (/<script\b(?![^>]*\bsrc\s*=)[^>]*>(.*?)<\/script>/sig) { print $1, "\0" }' "$tmp_dir/index.html"
)

if ((${#inline_scripts[@]} == 0)); then
  echo 'No inline script found in CyberChef index.html' >&2
  exit 1
fi

hashes=()
for inline_script in "${inline_scripts[@]}"; do
  hash=$(printf '%s' "$inline_script" | openssl dgst -sha256 -binary | base64 | tr -d '\n')
  hashes+=("sha256-$hash")
done
new_hashes=$(IFS=' '; printf '%s' "${hashes[*]}")
sed -i.bak -E "s#(inlineScriptHashes: ')[^']*(')#\1$new_hashes\2#" "$values_file"
rm -f "$values_file.bak"
echo "Updated CyberChef CSP hashes to $new_hashes"
