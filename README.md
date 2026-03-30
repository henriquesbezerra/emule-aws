# emule-aws

Emulador local de serviços AWS com foco em **Secrets Manager**: API compatível com AWS SDK / CLI (`X-Amz-Target`, JSON 1.1), persistência em **SQLite** e painel web (**Astro** + **Tailwind**).

**Licença:** [MIT](LICENSE).

## Repositório e imagem publicada

- **Código-fonte:** use o repositório Git para desenvolvimento, issues e contribuições.
- **Imagens (Docker Hub):**
  - API: `docker.io/<DOCKERHUB_USERNAME>/emule-aws`
  - Painel (SSR): `docker.io/<DOCKERHUB_USERNAME>/emule-aws-web`  
  Substitua `<DOCKERHUB_USERNAME>` pelo seu usuário ou organização no Docker Hub.

Tags sugeridas ao publicar (script local ou pipeline próprio):

- `latest`
- `sha-<curto>` — rastreabilidade pelo commit Git

Arquiteturas: use **uma** plataforma (rápido) ou **multi-arch** `linux/amd64` + `linux/arm64` (script pergunta).

## Uso rápido (Docker Hub)

```bash
docker run --rm \
  -p 4566:4566 \
  -v emule_aws_data:/data \
  -e EMULE_AWS_DB_PATH=/data/emule-aws.db \
  -e EMULE_AWS_ADMIN_TOKEN="seu-token" \
  -e EMULE_AWS_CORS_ORIGIN="http://localhost:4321" \
  <DOCKERHUB_USERNAME>/emule-aws:latest
```

O serviço escuta em `http://localhost:4566` por padrão (`EMULE_AWS_ADDR=:4566`).

### Variáveis de ambiente principais

| Variável | Descrição | Padrão |
|----------|-----------|--------|
| `EMULE_AWS_ADDR` | Endereço HTTP (`:porta`) | `:4566` |
| `EMULE_AWS_DB_PATH` | Caminho do SQLite | `./emule-aws.db` (no container use `/data/emule-aws.db` + volume) |
| `EMULE_AWS_ADMIN_TOKEN` | Token para rotas `/admin/*` | `local-dev-token` |
| `EMULE_AWS_CORS_ORIGIN` | Origem CORS permitida | `http://localhost:4321` |
| `EMULE_AWS_REGION` | Região simulada | `us-east-1` |
| `EMULE_AWS_ACCOUNT_ID` | Account ID simulado | `000000000000` |
| `EMULE_AWS_SECRET_MAX_SIZE_KB` | Tamanho máximo por secret | `64` |

## Docker Compose (API + painel SSR)

Sobe **dois** serviços na mesma rede: backend Go (`4566`) e frontend Astro em **SSR** (`4321`).

```bash
docker compose up --build
```

- **API:** `http://localhost:4566`
- **Painel:** `http://localhost:4321`

O compose define `PUBLIC_AWS_ENDPOINT=http://emule-aws:4566` no serviço web para o servidor Node (SSR) chamar a API pelo nome DNS interno.

Detalhes: [`backend/docs/container-run.md`](backend/docs/container-run.md).

**Só com imagens do Docker Hub (outro PC, um comando):** copie [`docker-compose.hub.yml`](docker-compose.hub.yml) (já referencia `henriquesbezerra/emule-aws` e `henriquesbezerra/emule-aws-web`) e execute:

```bash
docker compose -f docker-compose.hub.yml up -d
```

Tag opcional: `EMULE_AWS_TAG=sha-abc1234 docker compose -f docker-compose.hub.yml up -d`. API: `http://localhost:4566`, painel: `http://localhost:4321`.

### Imagem do frontend (SSR)

O [`frontend/Dockerfile`](frontend/Dockerfile) usa **multi-stage**: `npm run build` gera `dist/` e a imagem final contém só **`dist/`** + **`npm ci --omit=dev`** (sem `devDependencies`), sobre `node:22-alpine`, usuário não-root e healthcheck HTTP. Isso mantém o SSR e reduz o que entra na camada final em relação ao estágio de build completo.

## Build das imagens (local)

**Backend:**

```bash
docker build -f backend/Dockerfile -t <DOCKERHUB_USERNAME>/emule-aws:local .
```

**Frontend (SSR):**

```bash
docker build -f frontend/Dockerfile -t <DOCKERHUB_USERNAME>/emule-aws-web:local ./frontend
```

## Desenvolvimento

**Backend (Go):**

```bash
cd backend && go run ./cmd/emule-aws
```

**Frontend (Astro):**

```bash
cd frontend && npm install && npm run dev
```

Configure `PUBLIC_AWS_ENDPOINT` (ex.: `http://localhost:4566`) para o painel apontar para o emulador.

## Publicação no Docker Hub (máquina local)

Use o script interativo na raiz do clone:

```bash
chmod +x scripts/docker-hub-publish.sh
./scripts/docker-hub-publish.sh
```

O script pede **usuário/organização**, **token** ([Access Token](https://hub.docker.com/settings/security) do Docker Hub com permissão de push), opcionalmente **URL do repositório** (para labels OCI), se deseja **multi-arch**, e confirma antes do `docker login` e do push. Tags: `latest` e `sha-<curto>` para `emule-aws` e `emule-aws-web`.

Crie no Docker Hub os repositórios **`emule-aws`** e **`emule-aws-web`** (ou o primeiro push pode criá-los, conforme sua conta).

## Documentação

- Execução local: [`backend/docs/local-run.md`](backend/docs/local-run.md)
- Container: [`backend/docs/container-run.md`](backend/docs/container-run.md)
- Compatibilidade Secrets Manager: [`backend/docs/secretsmanager-compatibility.md`](backend/docs/secretsmanager-compatibility.md)

---

## Texto sugerido para a página do Docker Hub

**Short description (inglês):**

> Local AWS emulator (Secrets Manager + web console). AWS SDK/CLI compatible. SQLite-backed.

**Full description:** copie as seções **Uso rápido**, **Variáveis de ambiente** e o link **Documentação** deste README, ou mantenha o repositório como fonte canônica e adicione apenas um resumo + `docker pull` no Docker Hub.
