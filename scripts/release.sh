#!/usr/bin/env bash
set -euo pipefail

# Script rilis manual Backend ke Azure Container Registry (ACR).
# Jalankan dari root repo backend: ./scripts/release.sh v21 [deskripsi-singkat]

VERSION="${1:-}"
LABEL="${2:-}"

if [[ -z "$VERSION" ]]; then
  echo "Penggunaan: ./scripts/release.sh <tag-versi> [label-opsional]"
  echo "Contoh:     ./scripts/release.sh v21 org-sync"
  exit 1
fi

ACR_REGISTRY="${ACR_REGISTRY:-hmikregistry.azurecr.io}"
IMAGE_NAME="${IMAGE_NAME:-be-tempo}"
FULL_VERSION="${VERSION}${LABEL:+-$LABEL}"

echo "[1/4] Menjalankan unit test backend..."
go test -count=1 ./internal/... ./pkg/...

echo "[2/4] Membangun Docker image ($FULL_VERSION) untuk linux/amd64..."
docker build \
  --platform linux/amd64 \
  --build-arg "APP_VERSION=${FULL_VERSION}" \
  -t "${ACR_REGISTRY}/${IMAGE_NAME}:${VERSION}" \
  -t "${ACR_REGISTRY}/${IMAGE_NAME}:latest" \
  .

echo "[3/4] Push ${ACR_REGISTRY}/${IMAGE_NAME}:${VERSION} ke ACR..."
docker push "${ACR_REGISTRY}/${IMAGE_NAME}:${VERSION}"

echo "[4/4] Push ${ACR_REGISTRY}/${IMAGE_NAME}:latest ke ACR..."
docker push "${ACR_REGISTRY}/${IMAGE_NAME}:latest"

echo ""
echo "Selesai! Tag '${VERSION}' siap dipilih di Azure Portal -> Container App -> Revisions -> Create new revision."
