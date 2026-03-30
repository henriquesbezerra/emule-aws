# Contract: Secrets Manager (AWS SDK compatibility)

**Feature**: `/Users/henri/Codex/emule-aws/specs/001-secretsmanager-emulator/spec.md`  
**Date**: 2026-03-30

## Goal

Permitir que projetos cliente (principalmente Node.js) usem AWS SDK apontando para o endpoint local,
executando um subset de operações do Secrets Manager com payloads e erros compatíveis.

## Endpoint

- **Method**: `POST`
- **Path**: `/`

## Headers (mínimo)

- `Content-Type: application/x-amz-json-1.1` (ou `application/json` aceito)
- `X-Amz-Target: secretsmanager.<Action>`
  - Ex.: `secretsmanager.CreateSecret`
- Headers de assinatura SigV4 podem estar presentes (ex.: `Authorization`, `X-Amz-Date`).
  - No MVP: requests assinadas MUST ser aceitas; validação criptográfica pode ser desabilitada.

## Actions (subset inicial)

O subset inicial MUST cobrir o ciclo de vida essencial para uso local e painel:

- `CreateSecret`
- `GetSecretValue`
- `PutSecretValue`
- `UpdateSecret`
- `DeleteSecret`
- `DescribeSecret`
- `ListSecrets`

