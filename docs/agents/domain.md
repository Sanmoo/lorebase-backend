# Domain Docs

How the engineering skills should consume this repo's domain documentation when exploring the codebase.

## Before exploring, read these

- **`CONTEXT-MAP.md`** at the repo root — points at one `CONTEXT.md` per bounded context. Read each one relevant to the topic.
- **`CONTEXT.md`** in the context you're about to work in.
- **`docs/adr/`** at the repo root — read ADRs that touch the area you're about to work in.
- **`<service>/docs/adr/`** — context-scoped decisions for the service you're working in.

If any of these files don't exist, **proceed silently**. Don't flag their absence; don't suggest creating them upfront. The `/domain-modeling` skill (reached via `/grill-with-docs` and `/improve-codebase-architecture`) creates them lazily when terms or decisions actually get resolved.

## File structure

Multi-context repo. The bounded contexts mirror the service modules, as modeled in `lorebase-design/docs/domain-modeling/media-tracker.cml` (context map: `media-tracker_ContextMap.png`):

```text
/
├── CONTEXT-MAP.md                          ← points at one CONTEXT.md per context
├── docs/adr/                               ← system-wide decisions
├── game-catalog/                           ← GameCatalogContext
│   ├── CONTEXT.md
│   └── docs/adr/                           ← context-specific decisions
├── series-catalog/                         ← SeriesCatalogContext
│   ├── CONTEXT.md
│   └── docs/adr/
├── movie-catalog/                          ← MovieCatalogContext
│   ├── CONTEXT.md
│   └── docs/adr/
├── user-tracking/                          ← UserTrackingContext
│   ├── CONTEXT.md
│   └── docs/adr/
├── recommendation/                         ← RecommendationContext
│   ├── CONTEXT.md
│   └── docs/adr/
├── social-context/                         ← SocialContext
│   ├── CONTEXT.md
│   └── docs/adr/
└── experience-bff/                         ← ExperienceBFFContext
    ├── CONTEXT.md
    └── docs/adr/
```

Notes:

- `shared/` and `e2e/` are **not** bounded contexts — shared infrastructure and end-to-end tests.
- `ExperienceContext` (the frontend) lives in the separate `lorebase-frontend` repo.

## Use the glossary's vocabulary

When your output names a domain concept (in an issue title, a refactor proposal, a hypothesis, a test name), use the term as defined in `CONTEXT.md`. Don't drift to synonyms the glossary explicitly avoids.

If the concept you need isn't in the glossary yet, that's a signal — either you're inventing language the project doesn't use (reconsider) or there's a real gap (note it for `/domain-modeling`).

## Flag ADR conflicts

If your output contradicts an existing ADR, surface it explicitly rather than silently overriding:

> _Contradicts ADR-0007 (event-sourced orders) — but worth reopening because…_
