# Contract: Admin API (painel web)

**Feature**: `/Users/henri/Codex/emule-aws/specs/001-secretsmanager-emulator/spec.md`  
**Date**: 2026-03-30

## Goal

Oferecer endpoints simples para o painel web listar e editar secrets sem falar “protocolo AWS”.

## Base Path

- `/admin/api`

## Resources (mínimo)

### Listar secrets

- `GET /admin/api/secrets`

**Resposta**:
- Lista de secrets com `name`, `description`, `updated_at` e indicador de existência de valor.

### Detalhar secret

- `GET /admin/api/secrets/{name}`

### Criar/atualizar valor do secret

- `PUT /admin/api/secrets/{name}`

**Request body** (JSON):
- `value`: string
- `description`: string (opcional)

### Remover secret

- `DELETE /admin/api/secrets/{name}`

## Error model (painel)

- Respostas de erro MUST ser JSON com:
  - `error_code` (string)
  - `message` (string)

