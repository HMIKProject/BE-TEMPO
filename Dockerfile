FROM golang:alpine AS builder

ARG APP_VERSION=dev

WORKDIR /app

# Mengunduh dependensi
COPY go.mod go.sum ./
RUN go mod download

# Menyalin seluruh kode sumber
COPY . .

# Membangun binary dengan inject AppVersion dari build arg
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w -X main.AppVersion=${APP_VERSION}" \
    -o api cmd/api/main.go

# Image final yang ringan
FROM alpine:latest
WORKDIR /app

# Menyalin file binary dari tahap builder
COPY --from=builder /app/api .
COPY --from=builder /app/docs ./docs

# Port standar Azure Container Apps
EXPOSE 8080

CMD ["./api"]
