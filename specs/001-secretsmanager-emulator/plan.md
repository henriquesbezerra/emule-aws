# Implementation Plan: Emulador AWS com Secrets Manager

**Branch**: `001-secretsmanager-emulator` | **Date**: 2026-03-30 | **Spec**: `/Users/henri/Codex/emule-aws/specs/001-secretsmanager-emulator/spec.md`
**Input**: Feature specification from `/Users/henri/Codex/emule-aws/specs/001-secretsmanager-emulator/spec.md`

**Note**: This template is filled in by the `/speckit.plan` command. See `.specify/templates/plan-template.md` for the execution workflow.

## Summary

Construir um emulador local de serviços AWS iniciando por `secretsmanager`, com persistência
durável, compatibilidade suficiente com AWS SDK (especialmente Node.js) para integração de
projetos consumidores, e um painel web simples para consulta/edição de secrets. A arquitetura
deve permitir adição incremental de novos serviços no futuro.

## Technical Context

**Language/Version**: Go (backend) + Node.js (tooling do frontend Astro)  
**Primary Dependencies**:
- Backend: `net/http` como base (mínimo de libs externas); roteamento pode ser manual por path/header
  ou com uma lib pequena se realmente necessário.
- Frontend: Astro + Tailwind (evitar dependências extras).
**Storage**: SQLite (durável; arquivo local montável no container)  
**Testing**: `go test` (contratos/integrados focados em compatibilidade com SDK)  
**Target Platform**: execução local e em container Linux; compatível com macOS/Linux/Windows via Docker  
**Project Type**: web-service (emulador) + web-panel (UI) + container  
**Performance Goals**: adequado para desenvolvimento local; foco em previsibilidade e compatibilidade (não throughput máximo)  
**Constraints**:
- Mínimo de dependências externas (backend e frontend).
- API compatível com AWS SDK (principalmente Node.js) para o subset implementado.
- Persistência SQLite obrigatória.
**Scale/Scope**: MVP com Secrets Manager; arquitetura extensível para outros serviços (ex.: SQS) sem refatoração estrutural.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- [x] Go-first no backend (Princípio I)
- [x] Compatibilidade por contrato + compatível com AWS SDK (Princípio II)
- [x] SQLite como fonte de verdade (Princípio III)
- [x] Painel com Astro + Tailwind (Princípio IV)
- [x] Execução via container e extensibilidade (Princípio V)
- [x] Mínimo de dependências externas (Restrições e Padrões)

## Project Structure

### Documentation (this feature)

```text
specs/001-secretsmanager-emulator/
├── plan.md              # This file (/speckit.plan command output)
├── research.md          # Phase 0 output (/speckit.plan command)
├── data-model.md        # Phase 1 output (/speckit.plan command)
├── quickstart.md        # Phase 1 output (/speckit.plan command)
├── contracts/           # Phase 1 output (/speckit.plan command)
└── tasks.md             # Phase 2 output (/speckit.tasks command - NOT created by /speckit.plan)
```

### Source Code (repository root)

```text
backend/
├── cmd/
│   └── emule-aws/
├── internal/
│   ├── http/
│   ├── secretsmanager/
│   └── storage/
└── tests/

frontend/
├── src/
│   ├── components/
│   ├── pages/
│   └── services/
└── tests/
```

**Structure Decision**: Estrutura “web app” separando backend Go e frontend Astro para reduzir
acoplamento e permitir evoluir UI sem impactar o core do emulador.

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

N/A (nenhuma violação identificada no desenho atual).

## Phase 0 Output: Research

- `/Users/henri/Codex/emule-aws/specs/001-secretsmanager-emulator/research.md`

## Phase 1 Output: Design & Contracts

- **Data model**: `/Users/henri/Codex/emule-aws/specs/001-secretsmanager-emulator/data-model.md`
- **Contracts**:
  - `/Users/henri/Codex/emule-aws/specs/001-secretsmanager-emulator/contracts/secretsmanager-aws-sdk.md`
  - `/Users/henri/Codex/emule-aws/specs/001-secretsmanager-emulator/contracts/panel-admin-api.md`
- **Quickstart**: `/Users/henri/Codex/emule-aws/specs/001-secretsmanager-emulator/quickstart.md`

## Constitution Check (post-design)

- [x] AWS SDK compatibility tratada via contrato (`contracts/secretsmanager-aws-sdk.md`)
- [x] UI isolada via Admin API (`contracts/panel-admin-api.md`)
- [x] Persistência SQLite com versionamento (`data-model.md`)
