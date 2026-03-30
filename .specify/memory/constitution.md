<!--
Sync Impact Report
- Version change: 0.2.0 → 0.3.0
- Modified principles: V (distribuição) expandido com publicação em Docker Registry
- Added sections: "Política de Publicação Docker"
- Removed sections: N/A
- Templates requiring updates:
  - ✅ .specify/templates/plan-template.md (sem alteração necessária)
  - ✅ .specify/templates/spec-template.md (sem alteração necessária)
  - ✅ .specify/templates/tasks-template.md (sem alteração necessária)
  - ✅ .specify/templates/checklist-template.md (sem alteração necessária)
  - ✅ .specify/templates/agent-file-template.md (sem alteração necessária)
- Follow-up TODOs: N/A
-->

# emule-aws Constitution

## Core Principles

### I. Go-first, serviços pequenos e explícitos
O backend MUST ser implementado em Go. Cada serviço AWS emulado (ex.: `secretsmanager`,
`SQS`, etc.) MUST viver em um módulo/pacote claramente delimitado, com fronteiras de
dependência explícitas (ex.: `internal/secretsmanager`, `internal/storage`, `internal/http`).
O projeto MUST manter um “núcleo” reutilizável de infraestrutura (config, storage, logging,
HTTP) para permitir adicionar novos serviços com o mínimo de duplicação.

### II. Emulação pragmática e previsível (compatibilidade por contrato)
O objetivo é emular comportamentos essenciais da AWS de forma útil para desenvolvimento
local e testes. Cada endpoint/ação suportada MUST ter contrato documentado (inputs/outputs,
erros principais) e MUST ser determinístico. Quando a compatibilidade com AWS for parcial,
o sistema MUST deixar isso explícito (docs + respostas de erro claras), evitando “quase funciona”.

Além disso, os serviços emulados MUST ser compatíveis com o uso via AWS SDK (com foco em
Node.js `aws-sdk` / `@aws-sdk/*`), de forma que projetos NodeJs possam integrar apontando o
SDK para o endpoint local. Essa compatibilidade MUST ser tratada como requisito de contrato
(ex.: rotas, métodos, headers de assinatura/target quando aplicável, formatos de erro e payload).

### III. Persistência local com SQLite como fonte de verdade
O sistema MUST persistir dados em SQLite (não apenas em memória). O esquema MUST ser
migrável (mesmo que com migrações simples) e mudanças no modelo de dados MUST considerar
retrocompatibilidade quando possível. A camada de storage MUST ser isolada atrás de uma
interface para permitir trocar o backend de persistência no futuro, sem reescrever serviços.

### IV. Painel web simples e funcional (AstroJS + Tailwind)
Deve existir um painel web simples para operações humanas (ex.: listar secrets cadastrados).
O frontend MUST usar AstroJS e Tailwind. O painel MUST consumir a API local do emulador
(sem acoplamento direto ao SQLite) e priorizar UX básica: navegação clara, estados de loading,
e mensagens de erro úteis.

### V. Distribuição e extensibilidade (container + arquitetura para crescer)
O projeto MUST ser executável via container (imagem pronta para consumo por outros
projetos). A configuração MUST ser suportada por variáveis de ambiente e arquivos
(quando aplicável). Novos serviços AWS emulados MUST poder ser adicionados sem
alterar o desenho fundamental do sistema (roteamento, storage, observabilidade básica).

Além disso, o projeto MUST manter estratégia de publicação de imagem em Docker Registry
(ex.: Docker Hub) com tags versionadas e documentação de consumo. Releases MUST
fornecer ao menos uma tag estável versionada (ex.: `vX.Y.Z`) e uma tag operacional
(`latest`), quando aplicável à política de release.

## Restrições e Padrões do Projeto

- **Stack obrigatório**:
  - Backend: Go
  - Persistência: SQLite
  - Frontend: AstroJS + Tailwind
- **Escopo inicial**: entregar o serviço `secretsmanager` primeiro (MVP), com endpoints/ações
  e contratos bem definidos; demais serviços entram depois.
- **Isolamento de ambiente**: o emulador MUST rodar localmente e MUST NOT depender de
  acesso real à AWS para funcionar.
- **Observabilidade mínima**: logs MUST ser claros o suficiente para debugar requisições e
  efeitos no storage (sem vazar segredos em logs por padrão).
- **Segurança pragmática**: segredos MUST ser tratados como dados sensíveis (masking em UI/logs,
  e controles básicos para evitar exposição acidental).

## Workflow e Quality Gates

- **Qualidade**: mudanças em contratos/handlers/storage MUST vir acompanhadas de testes
  automatizados (unit e/ou integração) cobrindo o comportamento esperado e os principais erros.
- **Compatibilidade**: mudanças breaking em contratos MUST ser versionadas e documentadas.
- **Docs**: cada serviço emulado MUST ter documentação mínima de uso (ex.: endpoints suportados,
  exemplos, limitações).
- **Build/Run**: o projeto MUST ter um caminho simples para rodar localmente e via container
  (ex.: `make`/scripts), com defaults seguros.
- **Distribuição**: mudanças que afetem execução em container MUST validar build de imagem
  e documentação de uso para consumidores externos (pull/run/configuração).

## Política de Publicação Docker

- **Nomenclatura de imagem**: MUST definir repositório canônico (namespace + nome) e
  manter exemplos consistentes em toda documentação.
- **Tags**: MUST publicar pelo menos `vX.Y.Z`; `latest` é recomendada para consumo rápido.
- **Arquitetura**: SHOULD publicar imagem multi-arch (`linux/amd64`, `linux/arm64`) para
  facilitar uso em ambientes diversos (incl. Apple Silicon).
- **Reprodutibilidade**: build SHOULD ser determinístico, com `Dockerfile` versionado e
  dependências explicitadas.
- **Documentação mínima de consumo**: MUST incluir exemplos de `docker run`, variáveis de
  ambiente suportadas e portas expostas.

## Governance
<!-- Example: Constitution supersedes all other practices; Amendments require documentation, approval, migration plan -->

Esta constituição define regras não-negociáveis do projeto. Qualquer plano, spec ou tarefa
MUST estar em conformidade.

- **Processo de emenda**: toda mudança na constituição MUST registrar (a) motivação, (b) impacto
  em templates/docs, (c) plano de migração se houver breaking change.
- **Política de versão**:
  - MAJOR: mudança incompatível (ex.: troca de stack obrigatório, remoção/redefinição de princípio).
  - MINOR: adição de novo princípio/seção, ou expansão material de requisitos.
  - PATCH: clarificações sem mudança de significado.
- **Revisão de conformidade**: ao criar planos/specs, o “Constitution Check” MUST validar stack,
  persistência SQLite, UI Astro+Tailwind (quando aplicável), extensibilidade e containerização.

**Version**: 0.3.0 | **Ratified**: 2026-03-30 | **Last Amended**: 2026-03-30
