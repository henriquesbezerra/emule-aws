# Quickstart: Emulador AWS com Secrets Manager

**Branch**: `001-secretsmanager-emulator`  
**Date**: 2026-03-30

## Objetivo

Subir o emulador local (backend) e o painel web para gerenciar secrets, e testar integração via SDK.

## Pré-requisitos (ambiente de dev)

- Go instalado (versão conforme `plan.md`)
- Node.js instalado (para rodar o painel Astro)
- SQLite (embutido via driver; sem instalação separada necessária)

## Rodar localmente (dev)

1. Copiar variáveis de ambiente:
   - `cp .env.example .env`
2. Subir backend:
   - `make backend-run`
3. (Opcional) Subir frontend:
   - `cd frontend && npm install && npm run dev`
4. Abrir painel:
   - `http://localhost:4321/secrets`

## Teste rápido de integração via SDK (Node.js)

O objetivo é configurar o SDK para apontar ao endpoint local e executar operações suportadas.

- Definir `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY` e `AWS_REGION` com valores dummy
- Configurar o client do Secrets Manager para usar o endpoint do emulador local
- Executar `CreateSecret` e `GetSecretValue`

## Rodar via container

- `docker compose up --build`
- Endpoint backend: `http://localhost:4566`
- Banco SQLite persistido no volume `emule_aws_data`.

