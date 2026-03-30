# Research: Emulador AWS com Secrets Manager

**Feature**: `/Users/henri/Codex/emule-aws/specs/001-secretsmanager-emulator/spec.md`  
**Date**: 2026-03-30

## Decision: Protocolo para compatibilidade com AWS SDK (Node.js)

**Decision**: Implementar a superfície de entrada do Secrets Manager de forma compatível com
o padrão usado pelo AWS SDK para esse serviço (requisições HTTP `POST` para `/` com headers
como `X-Amz-Target` e payload JSON), aceitando assinatura SigV4 quando presente.

**Rationale**:
- O AWS SDK (v2 e v3) tende a usar `X-Amz-Target` + JSON para ações do Secrets Manager.
- A compatibilidade prática com o SDK vem de aceitar as mesmas rotas, métodos, headers e
formatos de payload/erro, mesmo que a validação criptográfica da assinatura seja opcional no
ambiente local.

**Alternatives considered**:
- Criar apenas uma API REST própria para o painel: rejeitado porque não atende o requisito de
compatibilidade com SDK para projetos cliente.
- Exigir validação completa de assinatura SigV4: possível, mas aumenta muito complexidade para
o MVP; pode ser um modo opcional futuro.

## Decision: Assinatura (SigV4) em ambiente local

**Decision**: Aceitar requests assinadas (headers `Authorization`, `X-Amz-Date`, `X-Amz-Security-Token`)
sem necessariamente validar a assinatura no MVP; registrar de forma segura (sem vazar segredos)
informações úteis para debug quando headers esperados estiverem ausentes.

**Rationale**:
- O SDK quase sempre assina por padrão; bloquear por validação completa pode atrapalhar o “happy path”.
- O objetivo principal é compatibilidade de integração; validação completa pode ser introduzida depois.

**Alternatives considered**:
- Desligar totalmente a necessidade de headers de assinatura: risco de incompatibilidade com SDK.

## Decision: Duas superfícies de API (AWS-compatível + Admin REST)

**Decision**: Ter uma superfície “AWS-compatível” para uso via SDK e uma “Admin API” simples
para o painel web operar (listar/editar).

**Rationale**:
- Mantém o painel simples (rotas claras) sem forçar o frontend a falar o protocolo AWS.
- Mantém compatibilidade com SDK sem contaminar a UI com detalhes de assinatura/targets.

**Alternatives considered**:
- Painel falar diretamente o mesmo endpoint AWS: aumenta complexidade do frontend sem benefício.

## Decision: Persistência e versionamento de secret

**Decision**: Persistir secrets em SQLite com histórico básico de versões (tabela de `secret_versions`)
para suportar “editar secret” e auditoria simples.

**Rationale**:
- Dá durabilidade e ajuda a manter rastreabilidade de mudanças.

**Alternatives considered**:
- Persistir apenas último valor: mais simples, mas limita evolução e diagnósticos.

## Decision: Dependências externas (mínimas)

**Decision**:
- Backend: priorizar `net/http`, `database/sql` e driver SQLite (dependência inevitável).
- Frontend: Astro + Tailwind, evitar bibliotecas de estado/SPA no MVP.

**Rationale**: atende a restrição de “menor número de libs externas” mantendo viabilidade.

