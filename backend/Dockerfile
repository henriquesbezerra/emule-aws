# syntax=docker/dockerfile:1

FROM golang:1.25-alpine AS builder
WORKDIR /app
ENV CGO_ENABLED=0
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ .
ARG VERSION=dev
RUN go build -trimpath -ldflags="-s -w" -o /emule-aws ./cmd/emule-aws

FROM alpine:3.20
RUN apk add --no-cache ca-certificates netcat-openbsd

ARG VERSION=dev
ARG REPO_URL=
LABEL org.opencontainers.image.title="emule-aws"
LABEL org.opencontainers.image.description="Emulador local de servicos AWS (Secrets Manager e painel web)"
LABEL org.opencontainers.image.source="${REPO_URL}"
LABEL org.opencontainers.image.licenses="MIT"
LABEL org.opencontainers.image.version="${VERSION}"

WORKDIR /app
COPY --from=builder /emule-aws /usr/local/bin/emule-aws

ENV EMULE_AWS_ADDR=:4566
ENV EMULE_AWS_DB_PATH=/data/emule-aws.db

EXPOSE 4566

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD nc -z 127.0.0.1 4566 || exit 1

ENTRYPOINT ["/usr/local/bin/emule-aws"]
