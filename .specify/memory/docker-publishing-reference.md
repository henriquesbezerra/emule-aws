# Docker Publishing Reference

## Objetivo

Padronizar como a imagem do `emule-aws` deve ser gerada e publicada em Docker Registry
para consumo externo (times, CI e ambientes de teste).

## Repositório canônico (placeholder)

- API: `<registry>/<namespace>/emule-aws`
- Painel SSR (Astro): `<registry>/<namespace>/emule-aws-web`
- Exemplos (Docker Hub): `docker.io/<namespace>/emule-aws`, `docker.io/<namespace>/emule-aws-web`

> Substituir `<registry>/<namespace>` pelo destino oficial antes do primeiro release.

## Tags recomendadas

- `vX.Y.Z` (obrigatória para release estável)
- `latest` (recomendada)
- `sha-<gitsha>` (opcional para rastreabilidade em CI)

## Build local da imagem

```bash
docker build -f backend/Dockerfile -t <registry>/<namespace>/emule-aws:vX.Y.Z .
docker tag <registry>/<namespace>/emule-aws:vX.Y.Z <registry>/<namespace>/emule-aws:latest
```

## Push (single-arch)

```bash
docker push <registry>/<namespace>/emule-aws:vX.Y.Z
docker push <registry>/<namespace>/emule-aws:latest
```

## Push multi-arch (recomendado)

```bash
docker buildx build \
  --platform linux/amd64,linux/arm64 \
  -f backend/Dockerfile \
  -t <registry>/<namespace>/emule-aws:vX.Y.Z \
  -t <registry>/<namespace>/emule-aws:latest \
  --push .
```

## Publicação (local)

Preferir o script `scripts/docker-hub-publish.sh` na máquina de desenvolvimento: pede credenciais
no terminal e publica as duas imagens sem armazenar tokens no repositório remoto.

Tags usuais: `latest` e `sha-<curto>` para `emule-aws` e `emule-aws-web`.

## Checklist de release de imagem

- Validar `docker compose up --build` localmente.
- Confirmar porta exposta (`4566`) e variáveis de ambiente documentadas.
- Executar smoke test após subir container (ex.: `ListSecrets` via endpoint local).
- Publicar tags versionadas e, quando aplicável, `latest`.
- Atualizar documentação de consumo do container.
