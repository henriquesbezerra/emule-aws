# Data Model: Emulador AWS com Secrets Manager

**Feature**: `/Users/henri/Codex/emule-aws/specs/001-secretsmanager-emulator/spec.md`  
**Date**: 2026-03-30

## Entidades

### Secret

**Descrição**: registro principal do segredo.

**Campos (conceituais)**:
- `id`: identificador interno
- `name`: identificador externo do secret (único)
- `description`: texto opcional
- `kms_key_id`: opcional (pode ser aceito e ignorado no MVP, mas armazenado para compatibilidade)
- `created_at`, `updated_at`, `deleted_at`: timestamps

**Regras**:
- `name` é único.
- `deleted_at` define remoção lógica (opcional; pode ser remoção física no MVP, desde que consistente).

### SecretVersion

**Descrição**: histórico de versões do valor do secret.

**Campos (conceituais)**:
- `id`: identificador interno
- `secret_id`: referência a `Secret`
- `version_id`: identificador da versão (string/UUID)
- `value`: conteúdo secreto (string/blob)
- `stages`: conjunto de rótulos de estágio (ex.: `AWSCURRENT`, `AWSPREVIOUS`) — pode iniciar simples.
- `created_at`

**Regras**:
- Uma versão pertence a exatamente um secret.
- Um secret pode ter N versões.
- Deve existir uma versão “corrente” por secret (representada por stage `AWSCURRENT`).

### ServiceCapability (opcional no armazenamento)

**Descrição**: declaração do que é suportado/não suportado (pode ser somente em documentação no MVP).

## Mapeamento para SQLite (proposta)

> Este documento descreve o modelo e regras. A implementação pode ajustar nomes/índices,
> mantendo as invariantes.

### Tabela `secrets`

- `id` INTEGER PRIMARY KEY
- `name` TEXT NOT NULL UNIQUE
- `description` TEXT NULL
- `kms_key_id` TEXT NULL
- `created_at` TEXT NOT NULL
- `updated_at` TEXT NOT NULL
- `deleted_at` TEXT NULL

**Índices**:
- UNIQUE(`name`)
- INDEX(`deleted_at`) (se usar soft delete)

### Tabela `secret_versions`

- `id` INTEGER PRIMARY KEY
- `secret_id` INTEGER NOT NULL REFERENCES `secrets`(`id`)
- `version_id` TEXT NOT NULL
- `value` BLOB NOT NULL
- `stages` TEXT NOT NULL (ex.: JSON array ou CSV simples)
- `created_at` TEXT NOT NULL

**Índices**:
- UNIQUE(`secret_id`, `version_id`)
- INDEX(`secret_id`)

## Transições de estado (alto nível)

- **Criar secret**: cria `secrets` + cria `secret_versions` com stage `AWSCURRENT`
- **Atualizar valor**: cria nova `secret_versions` com `AWSCURRENT` e move stage anterior para `AWSPREVIOUS`
- **Remover**: remove lógico/físico e impede leitura/listagem conforme regra escolhida

