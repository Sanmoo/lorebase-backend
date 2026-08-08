# Context Map

Os contextos delimitados deste repo espelham o modelo de domínio em `lorebase-design/docs/domain-modeling/media-tracker.cml` (context map: `media-tracker_ContextMap.png`). Cada contexto é um serviço Lambda Go.

`shared/` e `e2e/` **não** são contextos — infraestrutura compartilhada e testes end-to-end. `ExperienceContext` (frontend) vive no repo `lorebase-frontend`.

## Contexts

- [BookCatalog](./book-catalog/CONTEXT.md) — catálogo de livros com metadados do Google Books API (glossário criado)
- SeriesCatalog — catálogo de séries (TMDB); glossário criado lazily pelo domain-modeling
- MovieCatalog — catálogo de filmes (TMDB); glossário criado lazily
- GameCatalog — catálogo de jogos (IGDB/Twitch); glossário criado lazily
- UserTracking — rastreamento pessoal, avaliações e listas (core domain); glossário criado lazily
- Recommendation — sugestões de conteúdo para o usuário ocioso (core domain); glossário criado lazily
- SocialContext — perfis públicos, grafo social e feed de atividades (core domain); glossário criado lazily
- ExperienceBFF — agregação de APIs otimizadas para o frontend; glossário criado lazily

## Relationships

- **Catalogs → UserTracking**: UserTracking valida mídias via `MediaExists` (HTTP/Lambda, OHS/PL) antes de iniciar tracking
- **UserTracking → SocialContext**: domain events `TrackingActionCompleted` alimentam o feed de atividades; consultas a `/internal/summary/{userId}` alimentam discovery de usuários similares
- **UserTracking → Recommendation**: listas de interesse (`WANT_TO_WATCH`/`WANT_TO_PLAY`/`WANT_TO_READ`) alimentam sugestões
- **BFF → todos os domínios**: ExperienceBFF agrega catálogos, tracking, social e recommendation para o frontend
