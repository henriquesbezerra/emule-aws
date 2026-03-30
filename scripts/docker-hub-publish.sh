#!/usr/bin/env bash
# Publica emule-aws e emule-aws-web no Docker Hub a partir da máquina local.
# Credenciais são pedidas no terminal (token não ecoa); não as grave no repositório.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
cd "${ROOT}"

die() {
  echo "Erro: $*" >&2
  exit 1
}

command -v docker >/dev/null 2>&1 || die "Docker nao encontrado no PATH."

repo_url_from_git() {
  local url
  url="$(git config --get remote.origin.url 2>/dev/null || true)"
  [[ -z "${url}" ]] && { echo ""; return; }
  if [[ "${url}" =~ ^git@github.com: ]]; then
    echo "https://github.com/${url#git@github.com:}"
  elif [[ "${url}" =~ ^https?:// ]]; then
    echo "${url%.git}"
  else
    echo "${url}"
  fi
}

echo "=== Publicacao Docker Hub (local) — emule-aws + emule-aws-web ==="
echo ""

read -r -p "Usuario ou organizacao no Docker Hub: " DOCKER_USER
[[ -n "${DOCKER_USER// }" ]] || die "Usuario obrigatorio."

read -r -s -p "Token de acesso (recomendado) ou senha Docker Hub: " DOCKER_TOKEN
echo ""
[[ -n "${DOCKER_TOKEN}" ]] || die "Token/senha obrigatorio."

REPO_URL_DEFAULT="$(repo_url_from_git)"
if [[ -n "${REPO_URL_DEFAULT}" ]]; then
  read -r -p "URL publica do codigo (labels OCI) [${REPO_URL_DEFAULT}]: " REPO_URL
  REPO_URL="${REPO_URL:-${REPO_URL_DEFAULT}}"
else
  read -r -p "URL publica do codigo (labels OCI, ex.: https://github.com/voce/emule-aws): " REPO_URL
fi

read -r -p "Publicar multi-arch (linux/amd64 + linux/arm64)? Requer buildx e demora mais [s/N]: " MULTI
MULTI="$(echo "${MULTI:-n}" | tr '[:upper:]' '[:lower:]')"

SHORT_SHA="$(git rev-parse --short HEAD)"
FULL_SHA="$(git rev-parse HEAD)"

echo ""
echo "Imagens:"
echo "  ${DOCKER_USER}/emule-aws:latest"
echo "  ${DOCKER_USER}/emule-aws:sha-${SHORT_SHA}"
echo "  ${DOCKER_USER}/emule-aws-web:latest"
echo "  ${DOCKER_USER}/emule-aws-web:sha-${SHORT_SHA}"
echo ""

read -r -p "Confirmar login no Docker Hub e dar push? [s/N]: " CONFIRM
CONFIRM="$(echo "${CONFIRM:-n}" | tr '[:upper:]' '[:lower:]')"
[[ "${CONFIRM}" == "s" || "${CONFIRM}" == "sim" || "${CONFIRM}" == "y" ]] || die "Cancelado."

printf '%s\n' "${DOCKER_TOKEN}" | docker login -u "${DOCKER_USER}" --password-stdin \
  >/dev/null || die "Falha no docker login."

build_push_backend() {
  local -a args=(
    -f backend/Dockerfile
    -t "${DOCKER_USER}/emule-aws:latest"
    -t "${DOCKER_USER}/emule-aws:sha-${SHORT_SHA}"
    --build-arg "VERSION=${FULL_SHA}"
    --build-arg "REPO_URL=${REPO_URL}"
  )
  if [[ "${MULTI}" == "s" || "${MULTI}" == "sim" || "${MULTI}" == "y" ]]; then
    docker buildx build --platform linux/amd64,linux/arm64 \
      "${args[@]}" --push .
  else
    docker build "${args[@]}" .
    docker push "${DOCKER_USER}/emule-aws:latest"
    docker push "${DOCKER_USER}/emule-aws:sha-${SHORT_SHA}"
  fi
}

build_push_frontend() {
  local -a args=(
    -f frontend/Dockerfile
    -t "${DOCKER_USER}/emule-aws-web:latest"
    -t "${DOCKER_USER}/emule-aws-web:sha-${SHORT_SHA}"
    --build-arg "VERSION=${FULL_SHA}"
    --build-arg "REPO_URL=${REPO_URL}"
  )
  if [[ "${MULTI}" == "s" || "${MULTI}" == "sim" || "${MULTI}" == "y" ]]; then
    docker buildx build --platform linux/amd64,linux/arm64 \
      "${args[@]}" --push ./frontend
  else
    docker build "${args[@]}" ./frontend
    docker push "${DOCKER_USER}/emule-aws-web:latest"
    docker push "${DOCKER_USER}/emule-aws-web:sha-${SHORT_SHA}"
  fi
}

if [[ "${MULTI}" == "s" || "${MULTI}" == "sim" || "${MULTI}" == "y" ]]; then
  docker buildx version >/dev/null 2>&1 || die "docker buildx nao disponivel. Instale Docker Buildx ou escolha publicacao single-arch."
  # Garante builder padrao (Docker Desktop costuma ja configurar).
  docker buildx inspect >/dev/null 2>&1 || docker buildx create --use
fi

echo ""
echo ">>> Build + push: backend (emule-aws)..."
build_push_backend

echo ""
echo ">>> Build + push: frontend (emule-aws-web)..."
build_push_frontend

echo ""
echo "Concluido. Revise os repositorios em https://hub.docker.com/u/${DOCKER_USER}"

read -r -p "Executar docker logout (remove credenciais salvas do Docker Hub nesta maquina)? [S/n]: " DO_LOGOUT
DO_LOGOUT="$(echo "${DO_LOGOUT:-s}" | tr '[:upper:]' '[:lower:]')"
if [[ "${DO_LOGOUT}" != "n" && "${DO_LOGOUT}" != "nao" ]]; then
  docker logout >/dev/null 2>&1 || true
  echo "Sessao Docker Hub encerrada (docker logout)."
fi
