#!/usr/bin/env bash
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp" "$root/images/icp/dist" "$root/images/mi/dist"' EXIT

icp_image=${ICP_IMAGE:-icp-multi-node-icp:1.2.0}
mi_image=${MI_IMAGE:-icp-multi-node-mi:4.5.0}
broadcaster_image=${BROADCASTER_IMAGE:-icp-multi-node-broadcaster:0.1.0}
icp_url=${ICP_URL:-https://github.com/wso2/integration-control-plane/releases/download/v1.2.0/wso2-integration-control-plane-1.2.0.zip}
mi_url=${MI_URL:-https://github.com/wso2/product-micro-integrator/releases/download/v4.5.0/wso2mi-4.5.0.zip}

build_product() {
  local name=$1 url=$2 context=$3 archive="$tmp/$1.zip" unpacked="$tmp/$1"
  echo "Downloading $name"
  curl --fail --location --retry 3 --output "$archive" "$url"
  unzip -q "$archive" -d "$unpacked"
  local product_dir
  product_dir=$(find "$unpacked" -mindepth 1 -maxdepth 1 -type d | head -n 1)
  test -n "$product_dir"
  cp -R "$product_dir" "$context/dist"
}

build_product icp "$icp_url" "$root/images/icp"
build_product mi "$mi_url" "$root/images/mi"
docker build --tag "$icp_image" "$root/images/icp"
docker build --tag "$mi_image" "$root/images/mi"
docker build --file "$root/images/broadcaster/Dockerfile" --tag "$broadcaster_image" "$root"

echo "Built: $icp_image, $mi_image, $broadcaster_image"
