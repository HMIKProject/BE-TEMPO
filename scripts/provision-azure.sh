#!/usr/bin/env bash
set -euo pipefail

# Script provisioning 5 resource inti Azure untuk handover antar kabinet.
# Prasyarat: sudah menjalankan `az login` pada akun Azure for Students pengurus baru.
# Jalankan dengan env yang disesuaikan bila perlu:
#   RG_NAME=hmik-rg ACR_NAME=hmikregistrynew DB_SERVER=hmik-db-server-new ./scripts/provision-azure.sh

RG_NAME="${RG_NAME:-hmik-rg}"
LOCATION_APP="${LOCATION_APP:-southeastasia}"
LOCATION_DATA="${LOCATION_DATA:-indonesiacentral}"
ACR_NAME="${ACR_NAME:-hmikregistry}"
DB_SERVER="${DB_SERVER:-hmik-db-server}"
DB_NAME="${DB_NAME:-hmik_db}"
DB_ADMIN_USER="${DB_ADMIN_USER:-hmikadmin}"
CAE_NAME="${CAE_NAME:-hmik-corex-env}"
APP_NAME="${APP_NAME:-hmik-corex-api}"
INITIAL_TAG="${INITIAL_TAG:-latest}"

if [[ -z "${DB_ADMIN_PASSWORD:-}" ]]; then
  read -rsp "Masukkan password baru untuk PostgreSQL ($DB_ADMIN_USER): " DB_ADMIN_PASSWORD
  echo ""
fi

echo "[1/5] Membuat Resource Group: $RG_NAME ($LOCATION_DATA)..."
az group create --name "$RG_NAME" --location "$LOCATION_DATA"

echo "[2/5] Membuat Azure Container Registry: $ACR_NAME ($LOCATION_DATA)..."
az acr create \
  --resource-group "$RG_NAME" \
  --name "$ACR_NAME" \
  --sku Basic \
  --admin-enabled true \
  --location "$LOCATION_DATA"

echo "[3/5] Membuat Azure Database for PostgreSQL Flexible Server: $DB_SERVER ($LOCATION_DATA)..."
az postgres flexible-server create \
  --resource-group "$RG_NAME" \
  --name "$DB_SERVER" \
  --location "$LOCATION_DATA" \
  --admin-user "$DB_ADMIN_USER" \
  --admin-password "$DB_ADMIN_PASSWORD" \
  --sku-name Standard_B1ms \
  --tier Burstable \
  --storage-size 32 \
  --version 16 \
  --public-access 0.0.0.0

az postgres flexible-server db create \
  --resource-group "$RG_NAME" \
  --server-name "$DB_SERVER" \
  --database-name "$DB_NAME"

echo "[4/5] Membuat Container Apps Environment: $CAE_NAME ($LOCATION_APP)..."
az containerapp env create \
  --name "$CAE_NAME" \
  --resource-group "$RG_NAME" \
  --location "$LOCATION_APP"

ACR_SERVER="${ACR_NAME}.azurecr.io"
ACR_USER=$(az acr credential show --name "$ACR_NAME" --query username -o tsv)
ACR_PASS=$(az acr credential show --name "$ACR_NAME" --query "passwords[0].value" -o tsv)

echo "[5/5] Build & deploy awal image ke ACR lalu membuat Container App: $APP_NAME..."
az acr login --name "$ACR_NAME"
docker build --platform linux/amd64 --build-arg "APP_VERSION=v1-handover" -t "${ACR_SERVER}/be-tempo:${INITIAL_TAG}" .
docker push "${ACR_SERVER}/be-tempo:${INITIAL_TAG}"

az containerapp create \
  --name "$APP_NAME" \
  --resource-group "$RG_NAME" \
  --environment "$CAE_NAME" \
  --image "${ACR_SERVER}/be-tempo:${INITIAL_TAG}" \
  --target-port 8080 \
  --ingress external \
  --registry-server "$ACR_SERVER" \
  --registry-username "$ACR_USER" \
  --registry-password "$ACR_PASS" \
  --min-replicas 0 \
  --max-replicas 2

echo ""
echo "Selesai! Lanjutkan dengan:"
echo "1) Restore dump database ke ${DB_SERVER}.postgres.database.azure.com"
echo "2) Isi Environment Variables / Secrets di Azure Portal -> Container App ($APP_NAME) -> Secrets & Containers"
echo "3) Arahkan VITE_API_BASE_URL FE (atau CNAME DNS) ke FQDN baru Container App di atas."
