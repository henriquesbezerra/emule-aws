# Container Run

## Compose (API + painel SSR)

Na raiz do repositório:

```bash
docker compose up --build
```

Serviços:

| Serviço | Porta (host) | Descrição |
|---------|----------------|-----------|
| `emule-aws` | `4566` | API Go (AWS-compatible + admin) |
| `emule-aws-web` | `4321` | Painel Astro em modo **SSR** (`@astrojs/node` standalone) |

- API: `http://localhost:4566`
- Painel: `http://localhost:4321`

O frontend usa `PUBLIC_AWS_ENDPOINT=http://emule-aws:4566` na rede Docker para o **SSR** falar com a API pelo nome do serviço. O JavaScript no navegador continua usando `http://localhost:4566` (fallback) para chamadas diretas do browser quando as portas estão publicadas no host.

O SQLite da API persiste no volume `emule_aws_data` (`/data/emule-aws.db` no container da API).

### Imagens do Docker Hub (sem clonar o repo)

Na raiz do repositório existe [`docker-compose.hub.yml`](../../docker-compose.hub.yml) (ou copie só esse ficheiro para outro computador). As imagens apontam para `henriquesbezerra/emule-aws` e `henriquesbezerra/emule-aws-web`. Um comando:

```bash
docker compose -f docker-compose.hub.yml up -d
```

Tag opcional: `EMULE_AWS_TAG=latest` (padrão) ou `sha-<curto>`, etc.

## Apenas a API (imagem única)

```bash
docker build -f backend/Dockerfile -t emule-aws:local .
docker run --rm -p 4566:4566 -v emule_data:/data \
  -e EMULE_AWS_DB_PATH=/data/emule-aws.db \
  emule-aws:local
```

## Imagens publicadas (Docker Hub)

Após o CI na branch `main`:

- `docker.io/<DOCKERHUB_USERNAME>/emule-aws` — backend
- `docker.io/<DOCKERHUB_USERNAME>/emule-aws-web` — frontend SSR

Veja o [README](../../README.md) na raiz para `docker run`, variáveis e tags.
