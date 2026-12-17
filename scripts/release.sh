#!/usr/bin/env bash
set -euo pipefail

# Script rilis cepat Backend ke Azure Container Registry (ACR) & Container Apps.
# Jalankan dari root repo backend: ./scripts/release.sh v22 [deskripsi-singkat]
# Tambahkan DEPLOY=1 jika `az` CLI lokal sudah login untuk langsung update revisi Azure.

VERSION="${1:-}"
LABEL="${2:-}"
RG_NAME="${RG_NAME:-hmik-rg}"
APP_NAME="${APP_NAME:-hmik-corex-api}"
DEPLOY="${DEPLOY:-0}"
SKIP_PUSH="${SKIP_PUSH:-0}"
FAST_BUILD="${FAST_BUILD:-0}"

if [[ -z "$VERSION" ]]; then
  echo "Penggunaan: ./scripts/release.sh <tag-versi> [label-opsional]"
  echo "Contoh:     ./scripts/release.sh v22 panitia-pemira-rbac"
  echo "Auto-revisi: DEPLOY=1 ./scripts/release.sh v22 panitia-pemira-rbac"
  exit 1
fi

ACR_REGISTRY="${ACR_REGISTRY:-hmikregistry.azurecr.io}"
IMAGE_NAME="${IMAGE_NAME:-be-tempo}"
FULL_VERSION="${VERSION}${LABEL:+-$LABEL}"

echo "[1/4] Menjalankan unit test backend..."
go test -count=1 ./internal/... ./pkg/...

echo "[2/4] Membangun Docker image ($FULL_VERSION) untuk linux/amd64..."
build_standard() {
  [[ "$FAST_BUILD" != "1" ]] && docker build \
    --platform linux/amd64 \
    --build-arg "APP_VERSION=${FULL_VERSION}" \
    -t "${ACR_REGISTRY}/${IMAGE_NAME}:${VERSION}" \
    -t "${ACR_REGISTRY}/${IMAGE_NAME}:latest" \
    .
}

if ! build_standard; then
  echo "⚠️ Menggunakan jalur cepat offline cross-compile Go lokal (linux/amd64)..."
  BASE_IMAGE="${ACR_REGISTRY}/${IMAGE_NAME}:v21"
  if ! docker image inspect "$BASE_IMAGE" >/dev/null 2>&1; then
    BASE_IMAGE="${ACR_REGISTRY}/${IMAGE_NAME}:latest"
  fi
  FAST_CTX="$(mktemp -d)"
  trap 'rm -rf "$FAST_CTX"' EXIT
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w -X main.AppVersion=${FULL_VERSION}" \
    -o "${FAST_CTX}/api" cmd/api/main.go
  cp -r docs "${FAST_CTX}/docs"
  cat > "${FAST_CTX}/Dockerfile" <<EOF
FROM ${BASE_IMAGE}
WORKDIR /app
COPY api ./api
COPY docs ./docs
EXPOSE 8080
CMD ["./api"]
EOF
  docker build \
    --pull=false \
    --platform linux/amd64 \
    -t "${ACR_REGISTRY}/${IMAGE_NAME}:${VERSION}" \
    -t "${ACR_REGISTRY}/${IMAGE_NAME}:latest" \
    "$FAST_CTX"
fi

if [[ "$SKIP_PUSH" == "1" ]]; then
  echo "[3/4] & [4/4] Dilewati (SKIP_PUSH=1). Image lokal ${ACR_REGISTRY}/${IMAGE_NAME}:${VERSION} siap."
else
  echo "[3/4] Push ${ACR_REGISTRY}/${IMAGE_NAME}:${VERSION} ke ACR..."
  docker push "${ACR_REGISTRY}/${IMAGE_NAME}:${VERSION}"

  echo "[4/4] Push ${ACR_REGISTRY}/${IMAGE_NAME}:latest ke ACR..."
  docker push "${ACR_REGISTRY}/${IMAGE_NAME}:latest"
fi

IMAGE_REF="${ACR_REGISTRY}/${IMAGE_NAME}:${VERSION}"

if [[ "$DEPLOY" == "1" ]] && command -v az >/dev/null 2>&1; then
  echo "[5/5] Membuat & mengaktifkan revisi Azure Container App ($APP_NAME -> ${VERSION})..."
  az containerapp update --name "$APP_NAME" --resource-group "$RG_NAME" --image "$IMAGE_REF"
else
  echo ""
  echo "Selesai push image ke ACR! Pilih salah satu jalur cepat aktivasi revisi Azure:"
  echo "1) Azure Cloud Shell (klik ikon '>_' di portal.azure.com, 1 perintah):"
  echo "   az containerapp update -n ${APP_NAME} -g ${RG_NAME} --image ${IMAGE_REF}"
  echo "2) Azure Portal UI: ${RG_NAME} -> ${APP_NAME} -> Revisions and replicas -> Create new revision -> pilih Tag '${VERSION}' -> Create"
fi
echo ""
echo "Cek versi aktif: curl -s https://hmik-corex-api.jollydesert-d738a848.southeastasia.azurecontainerapps.io/version"
