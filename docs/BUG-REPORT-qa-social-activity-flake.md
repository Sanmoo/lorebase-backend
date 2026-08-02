# Bug Report — Atividade social de games some intermitentemente no QA (publish de evento engolido)

> **Documento de handoff** — issue em aberto, transferido para resolução em outra
> sessão do Pi. Este arquivo é auto-contido: contexto, evidências, cadeia de
> código, hipóteses e passos de investigação/verificação.

| Campo | Valor |
|---|---|
| **Repositório** | `lorebase-backend` |
| **Ambiente** | QA (workspace Terraform `qa`) — observado via suíte E2E |
| **Endpoint afetado** | `GET /profiles/{userId}/activity` (BFF `experience-bff` → `social-context`) |
| **Causador upstream** | `POST /tracking` (BFF → `user-tracking` → publish p/ `social-context`) |
| **Severidade** | Média — falha intermitente de 1 cenário E2E (1 em ~3 rodadas completas); evento de atividade some do feed sem erro visível |
| **Data do report** | 2026-08-01 |
| **Status** | **ABERTO** — sem fix; documentado para handoff |
| **Contexto** | Descoberto durante validação do fix `fix(game-catalog): fall back to IGDB provider on cache miss` (commit `4baa5ba`) |

---

## Resumo executivo

No QA, ao rodar a suíte E2E completa (`make test-e2e-qa`), o cenário
`Evento "jogo adicionado à lista" aparece na atividade`
(`e2e/features/games_social.feature:40`) falha **intermitentemente**: o
`POST /tracking` retorna 201, mas a consulta seguinte à atividade do usuário
retorna `{"items":[]}` — o evento `ADDED_TO_LIST` não chegou ao feed.

A causa estrutural está no `user-tracking`: o publish do evento de atividade
para o `social-context` é **síncrono mas com erro engolido**
(`_ = r.publisher.PublishTrackingActionCompleted(ctx, tac)` em
`user-tracking/internal/infrastructure/tracking_repository.go:566`). Se o
publish falha de forma transitória (lambda social-context aquecido com
throttling/erro momentâneo), o tracking é criado (201) mas o evento se perde
**para sempre**: os registros `OUTBOX#...` gravados na transação não têm
nenhum consumidor/drain no repositório.

## Impacto

- Feed de atividade (perfil) com eventos faltando para o usuário final — silencioso, sem erro.
- 1 cenário E2E flaky (~1 falha em 3 rodadas completas da suíte QA).
- Sem perda de dados de tracking em si (o tracking existe; só o evento social some).

## Reprodução / evidências

Rodadas da suíte QA (`make test-e2e-qa`, com `E2E_COGNITO_*` exportadas):

| Rodada | Resultado | Falha |
|---|---|---|
| 1 (pós-deploy) | 76/77 | `Detalhe_de_jogo_inexistente_retorna_404` — premissa velha do cenário (99999 é jogo real IGDB); **corrigido** no commit `d8967ed` (feature usa `999999999`) |
| 2 | 76/77 | **`Evento "jogo adicionado à lista" aparece na atividade`** — `items:[]` no feed após POST /tracking 201 |
| 3 | **77/77** | — |
| Cenário isolado (3x) | 3/3 pass | Não reproduz isolado → interferência/carga da suíte completa |

Falha observada (rodada 2):

```
Cenário: Evento "jogo adicionado à lista" aparece na atividade # features/games_social.feature:40
    E o body da resposta contém um item com `"mediaType": "GAME"` # features/games_social.feature:53
      Error: no item with "mediaType"="GAME" in body: {"items":[],"nextCursor":"","hasMore":false}
```

## Análise (cadeia de código)

Fluxo do cenário:

1. `POST /tracking` (BFF) → `user-tracking` `StartTrackingUseCase` → valida `MediaExists` via game-catalog → `TrackingDynamoRepository.Save`.
2. `Save` (`user-tracking/internal/infrastructure/tracking_repository.go:529-571`):
   - `TransactWriteItems` grava o tracking **e** registros `OUTBOX#<nano>#<eventId>` (TTL 300s) atomicamente (linhas 543-553, `toOutboxRecord` linha 601).
   - **Depois do commit**, publica inline: `_ = r.publisher.PublishTrackingActionCompleted(ctx, tac)` (linha 566) — **erro descartado**.
3. `SocialContextPublisher` (`user-tracking/internal/infrastructure/social_context_publisher.go:22`) faz `POST {SOCIAL_CONTEXT_URL}/internal/events/tracking-action-completed` com `userId/activityType/mediaId/mediaType/mediaTitle/metadata`. **Não envia `eventId`** (sem idempotência).
4. `social-context` `handleIngestActivity` (`social-context/cmd/api/main.go:876`) → `IngestActivityUseCase` grava o evento na tabela social.
5. Leitura: `GET /profiles/{userId}/activity` → `ListProfileActivityUseCase` (`social-context/internal/application/list_profile_activity.go`) → leitura direta do DynamoDB, **sem cache** → `items:[]` significa que o evento nunca foi gravado.

Fatos estruturais confirmados:

- **Erro de publish é engolido** (`tracking_repository.go:566`). Se falhar, `POST /tracking` responde 201 mesmo assim.
- **Outbox é write-only**: `OUTBOX#...` é gravado na transação mas **nenhum** código no repo lê/consome esses registros (grep `OUTBOX` só acha o writer). TTL de 300s expira e o evento morre. Não há replay/DLQ.
- **Sem idempotência no ingest**: o body do publish não carrega `eventId`; retry cego pode duplicar eventos no feed.
- `Delete` de tracking (`DeleteByUserAndMedia`) não publica eventos — o cleanup do E2E (`After` hook, `DELETE /tracking/{id}` via HTTP) não gera eventos-fantasma.
- Publish usa o `LambdaClient` compartilhado (`shared/pkg/aws/lambda_client.go`); em QA real, SigV4 + auth. Falhas transitórias (throttle, cold start, 5xx) caem no erro engolido.

## Hipóteses (a validar)

1. **Publish falhou de forma transitória** na rodada 2 (throttling/cold-start/timeout do lambda social-context durante a suíte) → evento perdido (outbox nunca drenado). **Mais provável.**
2. O ingest chegou ao social-context mas falhou ao gravar (erro mapeado p/ 4xx/5xx) — mesmo resultado: evento perdido.
3. Ordem/timing: o `After` hook de um cenário anterior apagou tracking via HTTP e o publish do cenário seguinte competiu com cleanup — menos provável (Delete não publica).

## Como investigar

1. **Reproduzir**: `make test-e2e-qa` 3–4x seguidas (creds `E2E_COGNITO_*` necessárias) até a falha aparecer de novo; ou rodar só o `games_social.feature` completo.
2. **Logs no momento da falha** (CloudWatch, workspace qa, janela do cenário):
   - `user-tracking` lambda: procurar erro de publish (hoje o `fmt.Printf`/log não existe — o erro é descartado sem log; se não houver log, isso em si é evidência da causa 1).
   - `social-context` lambda: procurar 4xx/5xx em `/internal/events/tracking-action-completed` ou erro no `IngestActivityUseCase`.
3. **Inspecionar a tabela social do QA** no momento da falha: conferir se `ACTIVITY#<userId>#...` existe para o usuário E2E após o 201 (prova de evento perdido vs. lido errado).
4. **Inspecionar outbox na tabela `user-tracking-qa`**: `SK begins_with OUTBOX#` — se houver registros não expirados, o publish não aconteceu/flou.
5. Leitura recomendada antes de mexer: `docs/superpowers/plans/` e `docs/superpowers/specs/` (se houver planos de eventos/outbox), `user-tracking/internal/application/start_tracking.go`, `social-context/internal/application/ingest_activity.go`.

## Sugestões de correção (avaliar trade-offs)

- **Mínimo (visibilidade)**: logar o erro do publish (`fmt.Printf` ou logger) em `tracking_repository.go:566` — transforma perda silenciosa em perda diagnosticável. Não resolve a perda.
- **Correto (replay)**: drenar o outbox — consumidor que lê `OUTBOX#...` e republca eventos pendentes (na própria `Save`, em background, ou trigger/lambda periódica). Exige idempotência no ingest: **incluir `eventId` no payload** do publisher e dedupe no `IngestActivityUseCase` (SK do evento com `eventId`).
- **Alternativa (retry inline)**: retry com backoff curto no publish antes de desistir (mantém 201 rápido? não — posterga o 201; avaliar). Continua sem garantia.
- **Contrato**: considerar publicar via stream (DynamoDB Streams → EventBridge) em vez de chamada síncrona — mudança maior de arquitetura, fora do escopo imediato.

## Como verificar o fix

1. `make test-unit` (root) — gates de coverage por módulo.
2. `make test-integration` + `make test-mutation` (root; `MUTATION_JOBS=4`).
3. `make test-e2e-qa` **3x consecutivas** — 77/77 nas três (era ~1 falha em 3 antes).
4. Teste unitário novo obrigatório: `Save` com publisher com erro → comportamento esperado (log? retry? outbox consumido?); e ingest com `eventId` duplicado → não duplica evento.
5. Deploy QA: `make deploy-qa-parallel` (default; fallback `make deploy-qa` se houver problema de ordenação).

## Contexto

- Suíte E2E backend: módulo `e2e/` (godog, features pt-BR). Cenários de atividade social: `features/games_social.feature`, `features/social_*.feature`, steps em `e2e/steps/social_steps.go` e `common_steps.go`.
- Cenário que falha usa o usuário E2E primário; o `After` hook limpa tracking via HTTP (`DELETE /tracking/{id}`) e items DynamoDB via `state.CleanupKeys`.
- Fix anterior relacionado (já mergeado em `main`): `4baa5ba` (game-catalog fallback IGDB) e `d8967ed` (cenário 404 usa id inexistente de verdade).
- Branch: trabalho em `main` diretamente; após resolver, commitar + push (convenção de mensagens: `fix(<scope>): ...`, `test(<scope>): ...`).
