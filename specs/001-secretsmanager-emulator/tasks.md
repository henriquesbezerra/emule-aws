# Tasks: Emulador AWS com Secrets Manager

**Input**: Design documents from `/specs/001-secretsmanager-emulator/`
**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/

**Tests**: Incluídas por exigência de qualidade/compatibilidade e critérios mensuráveis do spec.

**Organization**: Tasks agrupadas por user story para implementação e validação independentes.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Pode rodar em paralelo (arquivos diferentes, sem dependência direta)
- **[Story]**: User story vinculada (`US1`, `US2`, `US3`)
- Cada tarefa inclui path explícito

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Inicializar estrutura backend/frontend e base de execução local.

- [X] T001 Criar estrutura inicial em `backend/cmd/emule-aws/`, `backend/internal/`, `backend/tests/`, `frontend/src/` e `frontend/tests/`
- [X] T002 Inicializar módulo Go em `backend/go.mod` com dependências mínimas
- [X] T003 Inicializar projeto Astro + Tailwind em `frontend/` com dependências mínimas
- [X] T004 [P] Adicionar configuração de ambiente em `backend/internal/config/` e `.env.example`
- [X] T005 [P] Definir scripts de execução local em `Makefile` com backend e frontend

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Infraestrutura base obrigatória para todas as histórias.

**⚠️ CRITICAL**: Nenhuma user story começa antes desta fase.

- [X] T006 Criar camada de storage SQLite em `backend/internal/storage/sqlite/` (conexão, init, health)
- [X] T007 Criar migrações iniciais em `backend/internal/storage/migrations/` para `secrets` e `secret_versions`
- [X] T008 [P] Criar modelos/domínio base em `backend/internal/secretsmanager/domain/`
- [X] T009 [P] Implementar infraestrutura HTTP base em `backend/internal/http/` (server, middlewares, erro padrão)
- [X] T010 Implementar logging estruturado com masking de segredos em `backend/internal/http/middleware_logging.go`
- [X] T011 Implementar registry de serviços e interface `RegisterService` em `backend/internal/http/service_registry.go`
- [X] T012 Criar wiring da aplicação com boot por módulo em `backend/cmd/emule-aws/main.go`
- [X] T013 Criar Dockerfile em `backend/Dockerfile` e compose básico com volume SQLite em `docker-compose.yml`

**Checkpoint**: Base pronta para implementação das histórias.

---

## Phase 3: User Story 1 - Gerenciar secrets localmente (Priority: P1) 🎯 MVP

**Goal**: Permitir criar, listar, consultar, atualizar e remover secrets no emulador.

**Independent Test**: Executar ciclo completo CRUD de secret, incluindo conflito de versão e limite de tamanho, validando persistência após reinício.

### Tests for User Story 1

- [X] T014 [P] [US1] Criar testes de repositório SQLite em `backend/tests/integration/secrets_storage_test.go`
- [X] T015 [P] [US1] Criar testes de serviço com `version_id` otimista em `backend/tests/unit/secrets_service_test.go`
- [X] T016 [US1] Criar testes de handlers da Admin API em `backend/tests/integration/admin_api_secrets_test.go`
- [X] T017 [US1] Criar teste de limite configurável (default 64KB) em `backend/tests/integration/secret_size_limit_test.go`

### Implementation for User Story 1

- [X] T018 [P] [US1] Implementar repositório de secrets em `backend/internal/secretsmanager/repository/`
- [X] T019 [US1] Implementar serviço de negócio (`Create/Get/List/Update/Delete`) com controle por `version_id` em `backend/internal/secretsmanager/service/`
- [X] T020 [US1] Implementar validação de tamanho do secret via env (default 64KB) em `backend/internal/secretsmanager/limits.go`
- [X] T021 [US1] Implementar endpoints Admin API (`/admin/api/secrets`) em `backend/internal/http/admin_handlers.go`
- [X] T022 [US1] Implementar mapeamento de erros (incluindo conflito de versão e payload acima do limite) em `backend/internal/http/validation.go`
- [X] T023 [US1] Implementar teste de reinício para durabilidade SQLite em `backend/tests/integration/persistence_restart_test.go`

**Checkpoint**: US1 funcional e validável isoladamente.

---

## Phase 4: User Story 2 - Integrar via SDK em projetos cliente (Priority: P2)

**Goal**: Tornar o emulador compatível com uso via AWS SDK para operações suportadas.

**Independent Test**: Projeto Node.js de teste executa ações suportadas contra endpoint local e recebe erros compatíveis.

### Tests for User Story 2

- [X] T024 [P] [US2] Criar testes de contrato AWS compatível em `backend/tests/contract/aws_secretsmanager_contract_test.go`
- [X] T025 [US2] Criar teste de integração Node.js SDK em `backend/tests/integration/node_sdk_compat_test.go`

### Implementation for User Story 2

- [X] T026 [US2] Implementar endpoint AWS compatível `POST /` com roteamento por `X-Amz-Target` em `backend/internal/http/aws_compat_handler.go`
- [X] T027 [US2] Implementar ações suportadas (`CreateSecret`, `GetSecretValue`, `PutSecretValue`, `UpdateSecret`, `DeleteSecret`, `DescribeSecret`, `ListSecrets`) em `backend/internal/secretsmanager/aws_actions.go`
- [X] T028 [US2] Implementar tratamento de assinatura e respostas de erro compatíveis em `backend/internal/http/aws_compat_errors.go`
- [X] T029 [US2] Documentar matriz de capacidades suportadas/parciais/não suportadas em `backend/docs/secretsmanager-compatibility.md`

**Checkpoint**: US1 + US2 funcionando com integração SDK.

---

## Phase 5: User Story 3 - Operar por painel web simples (Priority: P3)

**Goal**: Permitir consulta e edição de secrets via painel web.

**Independent Test**: Usuário lista e edita secret no painel com token válido, recebendo feedback de sucesso/erro.

### Tests for User Story 3

- [X] T030 [P] [US3] Criar testes de integração da API do painel com token em `backend/tests/integration/panel_api_auth_test.go`
- [X] T031 [P] [US3] Criar testes de UI para listagem/edição em `frontend/tests/panel_secrets.test.ts`
- [X] T032 [US3] Criar validação mensurável de SC-002 (fluxo <= 2 minutos) em `frontend/tests/panel_task_time_checklist.md`

### Implementation for User Story 3

- [X] T033 [US3] Implementar middleware de token simples para Admin API em `backend/internal/http/admin_auth_middleware.go`
- [X] T034 [P] [US3] Implementar cliente do painel para Admin API com header de token em `frontend/src/services/secrets-api.ts`
- [X] T035 [US3] Implementar página de listagem em `frontend/src/pages/secrets.astro`
- [X] T036 [US3] Implementar componente de edição simples com `version_id` em `frontend/src/components/SecretEditor.astro`
- [X] T037 [US3] Implementar tratamento de loading/erro/sucesso no painel em `frontend/src/components/SecretFeedback.astro`

**Checkpoint**: Todas as user stories independentes funcionais.

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Ajustes finais de qualidade, operação e documentação.

- [X] T038 [P] Atualizar `specs/001-secretsmanager-emulator/quickstart.md` com comandos reais de execução
- [X] T039 Validar execução local completa (backend + frontend + SQLite) e registrar em `backend/docs/local-run.md`
- [X] T040 Validar execução via container e persistência com volume em `backend/docs/container-run.md`
- [X] T041 Revisar mensagens de erro e masking de segredos em logs/UI em `backend/internal/http/` e `frontend/src/components/`
- [X] T042 Limpeza de código e remoção de dependências externas desnecessárias em `backend/go.mod` e `frontend/package.json`

---

## Dependencies & Execution Order

### Phase Dependencies

- Setup (Phase 1) inicia imediatamente
- Foundational (Phase 2) depende de Setup e bloqueia histórias
- User Stories (Phases 3-5) dependem da conclusão da Phase 2
- Polish (Phase 6) depende das histórias desejadas concluídas

### User Story Dependencies

- **US1 (P1)**: inicia após Foundational
- **US2 (P2)**: inicia após US1 (reusa domínio/storage de secrets)
- **US3 (P3)**: inicia após US1 (depende da Admin API), pode seguir em paralelo ao fechamento de US2

### Parallel Opportunities

- T004, T005 em paralelo na Setup
- T008, T009 e T011 em paralelo na Foundational
- Testes marcados com [P] em todas as histórias
- T034 e T035 em paralelo no início da US3

---

## Parallel Example: User Story 1

```bash
Task: "T014 [US1] testes de repositório em backend/tests/integration/secrets_storage_test.go"
Task: "T015 [US1] testes de serviço em backend/tests/unit/secrets_service_test.go"
Task: "T018 [US1] repositório em backend/internal/secretsmanager/repository/"
```

---

## Parallel Example: User Story 2

```bash
Task: "T024 [US2] contratos AWS em backend/tests/contract/aws_secretsmanager_contract_test.go"
Task: "T026 [US2] handler AWS compat em backend/internal/http/aws_compat_handler.go"
Task: "T029 [US2] documentação de capacidade em backend/docs/secretsmanager-compatibility.md"
```

---

## Parallel Example: User Story 3

```bash
Task: "T031 [US3] testes UI em frontend/tests/panel_secrets.test.ts"
Task: "T034 [US3] cliente API em frontend/src/services/secrets-api.ts"
Task: "T035 [US3] página em frontend/src/pages/secrets.astro"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Finalizar Phase 1 e 2
2. Entregar US1 completa (incluindo FR-010 e FR-011)
3. Validar persistência + conflito por `version_id` + limite default 64KB
4. Demonstrar valor do MVP

### Incremental Delivery

1. Entregar US1 (CRUD + persistência + limites + concorrência)
2. Entregar US2 (compatibilidade AWS SDK)
3. Entregar US3 (painel + token Admin API + métrica SC-002)
4. Consolidar com Phase 6

